package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// ---- OTimeline engine: mactime bodyfile / FS super-timeline ----

type TLEntry struct {
	MD5, Name, Inode, Mode     string
	UID, GID                   int
	Size                       int64
	Atime, Mtime, Ctime, Btime time.Time
	Source                     string
}

type TLReport struct {
	Root       string
	Entries    []TLEntry
	Findings   []Finding
	Unreadable int
	Cut        bool
}

// maxEntries keeps the memory in bounds; reaching it is reported.
const maxEntries = 1000000

// fileMode writes type and permissions the way fls does: r/rrwxr-xr-x.
func fileMode(m os.FileMode) string {
	kind := "r"
	switch {
	case m.IsDir():
		kind = "d"
	case m&os.ModeSymlink != 0:
		kind = "l"
	case m&os.ModeNamedPipe != 0:
		kind = "p"
	case m&os.ModeSocket != 0:
		kind = "s"
	case m&os.ModeCharDevice != 0:
		kind = "c"
	case m&os.ModeDevice != 0:
		kind = "b"
	}
	p := []byte(m.Perm().String()[1:])
	for _, s := range []struct {
		on       bool
		at       int
		yes, not byte
	}{{m&os.ModeSetuid != 0, 2, 's', 'S'}, {m&os.ModeSetgid != 0, 5, 's', 'S'}, {m&os.ModeSticky != 0, 8, 't', 'T'}} {
		if s.on && p[s.at] == 'x' {
			p[s.at] = s.yes
		} else if s.on {
			p[s.at] = s.not
		}
	}
	return kind + "/" + kind + string(p)
}

// birthTime asks statx for the creation time; zero when the file system has none.
func birthTime(path string) time.Time {
	number := map[string]uintptr{"amd64": 332, "arm64": 291, "386": 383, "arm": 397, "riscv64": 291}[runtime.GOARCH]
	name, err := syscall.BytePtrFromString(path)
	if number == 0 || err != nil {
		return time.Time{}
	}
	var buf [256]byte
	const atFdcwd, noFollow, wantBirth = -100, 0x100, 0x800
	dir := atFdcwd
	_, _, e := syscall.Syscall6(number, uintptr(dir), uintptr(unsafe.Pointer(name)), noFollow, wantBirth, uintptr(unsafe.Pointer(&buf[0])), 0)
	if e != 0 || binary.NativeEndian.Uint32(buf[0:])&wantBirth == 0 {
		return time.Time{}
	}
	return time.Unix(int64(binary.NativeEndian.Uint64(buf[80:])), int64(binary.NativeEndian.Uint32(buf[88:]))).UTC()
}

// buildTimeline reads a folder or, when input is a file, a bodyfile.
func buildTimeline(input string) (*TLReport, error) {
	st, err := os.Stat(input)
	if err != nil {
		return nil, err
	}
	var rep *TLReport
	if st.IsDir() {
		root, err := filepath.EvalSymlinks(input)
		if err != nil {
			return nil, err
		}
		if rep, err = walkTimeline(root, maxEntries); err != nil {
			return nil, err
		}
	} else if rep, err = readBodyfile(input); err != nil {
		return nil, err
	}
	rep.Findings = detectTimelineAnomalies(rep.Entries)
	return rep, nil
}

func walkTimeline(root string, limit int) (*TLReport, error) {
	rep := &TLReport{Root: root, Entries: []TLEntry{}}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			rep.Unreadable++
			return nil
		}
		if len(rep.Entries) >= limit {
			rep.Cut = true
			return filepath.SkipAll
		}
		info, err := d.Info()
		if err != nil {
			rep.Unreadable++
			return nil
		}
		ent := TLEntry{MD5: "0", Name: path, Inode: "0", Mode: fileMode(info.Mode()), Size: info.Size(),
			Mtime: info.ModTime().UTC(), Btime: birthTime(path), Source: "folder"}
		if s, ok := info.Sys().(*syscall.Stat_t); ok {
			ent.Inode, ent.UID, ent.GID = strconv.FormatUint(uint64(s.Ino), 10), int(s.Uid), int(s.Gid)
			ent.Atime = time.Unix(int64(s.Atim.Sec), int64(s.Atim.Nsec)).UTC()
			ent.Ctime = time.Unix(int64(s.Ctim.Sec), int64(s.Ctim.Nsec)).UTC()
		}
		rep.Entries = append(rep.Entries, ent)
		return nil
	})
	return rep, err
}

// readBodyfile: most lines must be bodyfile lines, else the file is something else.
func readBodyfile(path string) (*TLReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rep, bad := &TLReport{Root: path, Entries: []TLEntry{}}, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<16), 1<<24)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e, err := parseBodyfileLine(line)
		if err != nil {
			if bad++; bad > 50 && bad > len(rep.Entries) {
				break
			}
			continue
		}
		if len(rep.Entries) >= maxEntries {
			rep.Cut = true
			break
		}
		rep.Entries = append(rep.Entries, *e)
	}
	if err := sc.Err(); err != nil && len(rep.Entries) == 0 || len(rep.Entries) == 0 || bad > len(rep.Entries) {
		return nil, fmt.Errorf("%s is neither a folder nor a bodyfile", path)
	}
	rep.Unreadable = bad
	return rep, nil
}

var bodyEscape = strings.NewReplacer("|", "\\x7c", "\n", "\\n", "\r", "\\r")

func unixOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func entryToBodyfile(e TLEntry) string {
	// mactime bodyfile format: MD5|name|inode|mode|UID|GID|size|atime|mtime|ctime|crtime
	return fmt.Sprintf("%s|%s|%s|%s|%d|%d|%d|%d|%d|%d|%d",
		e.MD5, bodyEscape.Replace(e.Name), e.Inode, e.Mode, e.UID, e.GID, e.Size,
		unixOrZero(e.Atime), unixOrZero(e.Mtime), unixOrZero(e.Ctime), unixOrZero(e.Btime))
}

func parseBodyfileLine(line string) (*TLEntry, error) {
	parts := strings.Split(line, "|")
	if len(parts) < 11 {
		return nil, fmt.Errorf("bad bodyfile line")
	}
	n := len(parts) // a name may hold the separator itself
	name, rest := strings.Join(parts[1:n-9], "|"), parts[n-9:]
	var num [7]int64
	for i, p := range rest[2:] {
		v, err := strconv.ParseInt(strings.SplitN(strings.TrimSpace(p), ".", 2)[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("bad number %q", p)
		}
		num[i] = v
	}
	at := func(v int64) time.Time {
		if v == 0 {
			return time.Time{}
		}
		return time.Unix(v, 0).UTC()
	}
	return &TLEntry{MD5: parts[0], Name: name, Inode: rest[0], Mode: rest[1], UID: int(num[0]), GID: int(num[1]), Size: num[2],
		Atime: at(num[3]), Mtime: at(num[4]), Ctime: at(num[5]), Btime: at(num[6]), Source: "bodyfile"}, nil
}

func detectTimelineAnomalies(entries []TLEntry) []Finding {
	findings := []Finding{}
	stamp := func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }
	soon := time.Now().Add(24 * time.Hour)
	bucket := map[int64]int{}
	for _, e := range entries {
		for _, t := range []struct {
			name string
			at   time.Time
		}{{"modified", e.Mtime}, {"changed", e.Ctime}, {"accessed", e.Atime}, {"birth", e.Btime}} {
			if t.at.After(soon) {
				findings = append(findings, Finding{Severity: "medium", Title: "Time in the future", Evidence: t.name + " " + stamp(t.at),
					Category: "anomaly", Mitre: []string{"T1070.006"}, Location: e.Name})
				break
			}
		}
		if !e.Btime.IsZero() && !e.Ctime.IsZero() && e.Ctime.Before(e.Btime.Add(-time.Second)) {
			findings = append(findings, Finding{Severity: "low", Title: "Changed before birth", Evidence: "changed " + stamp(e.Ctime) + ", birth " + stamp(e.Btime),
				Description: "the clock was set back, or the times come from another file system", Category: "macb", Mitre: []string{"T1070.006"}, Location: e.Name})
		}
		if l := strings.ToLower(e.Name); (strings.Contains(l, "/tmp/") || strings.Contains(l, "/temp/")) && e.Size > 50<<20 {
			findings = append(findings, Finding{Severity: "info", Title: "Large temporary file", Evidence: formatBytes(e.Size), Category: "size", Mitre: []string{"T1005"}, Location: e.Name})
		}
		if !e.Ctime.IsZero() {
			bucket[e.Ctime.Unix()]++
		}
	}
	// many files changed in one second: unpacking, copying, installing or encrypting
	type burst struct {
		at int64
		n  int
	}
	var bursts []burst
	for at, n := range bucket {
		if n >= 20 {
			bursts = append(bursts, burst{at, n})
		}
	}
	sort.Slice(bursts, func(i, j int) bool {
		return bursts[i].n > bursts[j].n || bursts[i].n == bursts[j].n && bursts[i].at < bursts[j].at
	})
	for i, b := range bursts {
		if i == 20 {
			break
		}
		findings = append(findings, Finding{Severity: "info", Title: "Many files changed in one second", Evidence: fmt.Sprintf("%d files at %s UTC", b.n, stamp(time.Unix(b.at, 0).UTC())),
			Description: "usual for unpacking, copying or installing", Category: "burst", Location: stamp(time.Unix(b.at, 0).UTC())})
	}
	return findings
}

// eventRows is the timeline itself: one row for every different time of a file,
// oldest first. MACB tells which of its times fall on that moment.
func eventRows(entries []TLEntry) [][]string {
	type event struct {
		at   time.Time
		macb string
		e    *TLEntry
	}
	var events []event
	for i := range entries {
		e := &entries[i]
		marks := map[int64][]byte{}
		var order []time.Time
		for k, t := range []time.Time{e.Mtime, e.Atime, e.Ctime, e.Btime} {
			if t.IsZero() {
				continue
			}
			s := t.Unix()
			if marks[s] == nil {
				marks[s] = []byte("....")
				order = append(order, t)
			}
			marks[s][k] = "macb"[k]
		}
		for _, t := range order {
			events = append(events, event{t, string(marks[t.Unix()]), e})
		}
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].at.Before(events[j].at) })
	rows := make([][]string, len(events))
	for i, v := range events {
		rows[i] = []string{v.at.Format("2006-01-02 15:04:05"), v.macb, strconv.FormatInt(v.e.Size, 10), v.e.Mode,
			strconv.Itoa(v.e.UID), strconv.Itoa(v.e.GID), v.e.Inode, v.e.Name}
	}
	return rows
}

func tlToReport(rep *TLReport) *Report {
	r := newReport(rep.Root)
	r.Meta["entries"] = strconv.Itoa(len(rep.Entries))
	for _, f := range rep.Findings {
		r.add(f)
	}
	if rep.Unreadable > 0 {
		r.add(Finding{Severity: "info", Title: "Not everything could be read", Evidence: strconv.Itoa(rep.Unreadable) + " entries", Category: "summary", Location: rep.Root})
	}
	if rep.Cut {
		r.add(Finding{Severity: "low", Title: "Timeline is cut", Evidence: fmt.Sprintf("only the first %d entries were read", len(rep.Entries)), Category: "summary", Location: rep.Root})
	}
	if len(rep.Entries) == 0 {
		r.Unknown = true
	}
	r.Table = &ReportTable{Title: "Timeline (UTC)", Headers: []string{"Time", "MACB", "Size", "Mode", "UID", "GID", "Inode", "Name"}, Rows: eventRows(rep.Entries)}
	return r
}
