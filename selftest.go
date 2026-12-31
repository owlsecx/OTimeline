package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func runSelfTest() int {
	banner()
	header("Self-Test — walk / parse / timeline / export engines")
	pass, fail := 0, 0
	check := func(name string, cond bool) {
		if cond {
			pass++
			fmt.Println("  " + col("[✔] ", GRN) + col(name, W))
		} else {
			fail++
			fmt.Println("  " + col("[✘] ", R) + col(name, W))
		}
	}

	// Build a small temp tree and walk it.
	dir, _ := os.MkdirTemp("", "otl-st-")
	defer os.RemoveAll(dir)
	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(dir, "sub", "b.bin"), make([]byte, 2048), 0644)

	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	os.Chtimes(filepath.Join(dir, "a.txt"), old.Add(time.Hour), old)
	rep, err := buildTimeline(dir)
	check("walkTimeline returns without error", err == nil)
	check("walkTimeline finds the files", rep != nil && len(rep.Entries) >= 2)

	for _, e := range rep.Entries {
		if strings.HasSuffix(e.Name, "a.txt") {
			check("modified, accessed and changed are three different times", e.Mtime.Equal(old) && e.Atime.Equal(old.Add(time.Hour)) && e.Ctime.After(old.Add(time.Hour)))
			check("mode as stored", e.Mode == "r/rrw-r--r--")
		}
	}
	_, err = buildTimeline(filepath.Join(dir, "none"))
	check("a missing path is an error", err != nil)
	_, err = buildTimeline(filepath.Join(dir, "a.txt"))
	check("a file that is no bodyfile is an error", err != nil)
	r := tlToReport(rep)
	check("tlToReport produces a report", r != nil)

	// Bodyfile parse of a known line.
	bl := "d41d8cd98f00b204e9800998ecf8427e|/etc/passwd|128|-rwxr-xr-x|0|0|1024|1609459200|1609459200|1609459200|1609459200"
	e, perr := parseBodyfileLine(bl)
	check("parseBodyfileLine parses a valid line", perr == nil && e != nil)
	check("parseBodyfileLine extracts name+size", e != nil && e.Name == "/etc/passwd" && e.Size == 1024)
	check("parseBodyfileLine rejects a short line", func() bool { _, er := parseBodyfileLine("too|few"); return er != nil }())

	// Bodyfile round-trip: entry -> line -> parse keeps the name.
	if e != nil {
		round, rerr := parseBodyfileLine(entryToBodyfile(*e))
		check("entryToBodyfile round-trips name", rerr == nil && round != nil && round.Name == e.Name)
	}

	// Exports.
	check("exportTXT non-empty", len(exportTXT(r)) > 0)
	js := exportJSON(r)
	var v interface{}
	check("exportJSON is valid JSON", json.Unmarshal([]byte(js), &v) == nil)

	// Reference tables.
	check("source types non-empty", len(timelineSourceRows()) > 0)
	check("ATT&CK rows non-empty", len(attckRows()) > 0)
	check("bodyfield docs non-empty", len(allBodyfieldDocs()) > 0)

	// Demo pipeline.
	check("runDemo produces a report", runDemo() != nil)

	fmt.Println()
	rule()
	if fail == 0 {
		okMsg(fmt.Sprintf("ALL %d CHECKS PASSED", pass))
		return 0
	}
	errMsg(fmt.Sprintf("%d passed, %d FAILED", pass, fail))
	return 1
}
