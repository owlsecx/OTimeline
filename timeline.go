package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---- OTimeline engine: mactime bodyfile / FS super-timeline ----

type TLEntry struct {
	MD5, Name, Inode, Mode     string
	UID, GID                   int
	Size                       int64
	Atime, Mtime, Ctime, Btime time.Time
	Source                     string
	Anomaly                    []string
}

type TLReport struct {
	Root                   string
	Entries                []TLEntry
	WindowStart, WindowEnd time.Time
	Findings               []Finding
}

var bodyfileModeMap = map[string]string{
	"r/rrwxrwxrwx": "regular", "-/-rwxrwxrwx": "regular", "d/drwxrwxrwx": "dir",
}

func walkTimeline(root string, maxFiles int) (*TLReport, error) {
	rep := &TLReport{Root: root, Entries: []TLEntry{}, Findings: []Finding{}}
	count := 0
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		if info.IsDir() && path != root { /* still record dirs */
		}
		if maxFiles > 0 && count >= maxFiles {
			return io.EOF
		}
		mode := "r/rrw-r--r--"
		if info.IsDir() {
			mode = "d/drwxr-xr-x"
		}
		mt := info.ModTime().UTC()
		ent := TLEntry{
			MD5: "0", Name: path, Inode: "0", Mode: mode, UID: 0, GID: 0,
			Size: info.Size(), Atime: mt, Mtime: mt, Ctime: mt, Btime: mt, Source: "fs-walk",
		}
		// anomaly: future timestamps
		if mt.After(time.Now().Add(24 * time.Hour)) {
			ent.Anomaly = append(ent.Anomaly, "future-mtime")
			rep.Findings = append(rep.Findings, Finding{Severity: "medium", Title: "Future mtime", Evidence: path, Category: "anomaly", Mitre: []string{"T1070.006"}, Location: path})
		}
		if info.Size() == 0 && !info.IsDir() {
			ent.Anomaly = append(ent.Anomaly, "zero-byte")
		}
		rep.Entries = append(rep.Entries, ent)
		count++
		return nil
	})
	if err == io.EOF {
		err = nil
	}
	return rep, err
}

func entryToBodyfile(e TLEntry) string {
	// mactime bodyfile format: MD5|name|inode|mode|UID|GID|size|atime|mtime|ctime|crtime
	return fmt.Sprintf("%s|%s|%s|%s|%d|%d|%d|%d|%d|%d|%d",
		e.MD5, e.Name, e.Inode, e.Mode, e.UID, e.GID, e.Size,
		e.Atime.Unix(), e.Mtime.Unix(), e.Ctime.Unix(), e.Btime.Unix())
}

func parseBodyfileLine(line string) (*TLEntry, error) {
	parts := strings.Split(line, "|")
	if len(parts) < 11 {
		return nil, fmt.Errorf("bad bodyfile line")
	}
	size, _ := strconv.ParseInt(parts[6], 10, 64)
	au, _ := strconv.ParseInt(parts[7], 10, 64)
	mu, _ := strconv.ParseInt(parts[8], 10, 64)
	cu, _ := strconv.ParseInt(parts[9], 10, 64)
	bu, _ := strconv.ParseInt(parts[10], 10, 64)
	uid, _ := strconv.Atoi(parts[4])
	gid, _ := strconv.Atoi(parts[5])
	return &TLEntry{MD5: parts[0], Name: parts[1], Inode: parts[2], Mode: parts[3], UID: uid, GID: gid, Size: size,
		Atime: time.Unix(au, 0).UTC(), Mtime: time.Unix(mu, 0).UTC(), Ctime: time.Unix(cu, 0).UTC(), Btime: time.Unix(bu, 0).UTC(), Source: "bodyfile"}, nil
}

func filterWindow(entries []TLEntry, start, end time.Time) []TLEntry {
	out := []TLEntry{}
	for _, e := range entries {
		t := e.Mtime
		if (start.IsZero() || !t.Before(start)) && (end.IsZero() || !t.After(end)) {
			out = append(out, e)
		}
	}
	return out
}

func detectTimelineAnomalies(entries []TLEntry) []Finding {
	findings := []Finding{}
	// sort by mtime and look for bursts
	sorted := append([]TLEntry{}, entries...)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Mtime.Before(sorted[i].Mtime) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	_ = sorted
	// MACB inconsistency: ctime before btime heavily
	for _, e := range entries {
		if !e.Btime.IsZero() && !e.Ctime.IsZero() && e.Ctime.Before(e.Btime.Add(-time.Second)) {
			findings = append(findings, Finding{Severity: "low", Title: "ctime before birth", Evidence: e.Name, Category: "macb", Mitre: []string{"T1070.006"}, Location: e.Name})
		}
		if strings.Contains(strings.ToLower(e.Name), "temp") && e.Size > 50<<20 {
			findings = append(findings, Finding{Severity: "info", Title: "Large temp file", Evidence: formatBytes(e.Size), Category: "size", Mitre: []string{"T1005"}, Location: e.Name})
		}
	}
	if len(entries) > 100 {
		// density: many files same second
		bucket := map[int64]int{}
		for _, e := range entries {
			bucket[e.Mtime.Unix()]++
		}
		for ts, n := range bucket {
			if n >= 20 {
				findings = append(findings, Finding{Severity: "medium", Title: "Timestamp burst", Description: fmt.Sprintf("%d files at unix %d", n, ts), Evidence: fmt.Sprintf("count=%d", n), Category: "burst", Mitre: []string{"T1070.006", "T1564"}, Location: fmt.Sprintf("ts=%d", ts)})
			}
		}
	}
	return findings
}

func tlToReport(rep *TLReport) *Report {
	r := newReport(rep.Root)
	r.Meta["entries"] = fmt.Sprintf("%d", len(rep.Entries))
	for _, f := range rep.Findings {
		r.add(f)
	}
	for _, f := range detectTimelineAnomalies(rep.Entries) {
		r.add(f)
	}
	r.add(Finding{Severity: "info", Title: "Timeline built", Description: fmt.Sprintf("%d entries from %s", len(rep.Entries), rep.Root), Category: "summary", Mitre: []string{"T1083"}, Location: rep.Root})
	return r
}
