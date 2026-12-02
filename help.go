package main

import (
	"fmt"
	"strings"
)

// ---- OWL house help (shared layout) ----
type owlHelpItem struct{ key, text string }

func owlHelpWrap(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	out := []string{}
	cur := ""
	for _, w := range words {
		if cur != "" && len([]rune(cur))+1+len([]rune(w)) > width {
			out = append(out, cur)
			cur = w
		} else if cur == "" {
			cur = w
		} else {
			cur += " " + w
		}
	}
	out = append(out, cur)
	return out
}

func owlHelpTitle(t string) { fmt.Println(); fmt.Println("  " + col("▸ "+t, B+CY)) }

func owlHelpPara(lines []string) {
	for _, l := range lines {
		for _, w := range owlHelpWrap(l, 60) {
			fmt.Println("    " + col(w, W))
		}
	}
}

func owlHelpRows(items []owlHelpItem) {
	kw := 0
	for _, it := range items {
		if n := len([]rune(it.key)); n > kw {
			kw = n
		}
	}
	for _, it := range items {
		k := "[" + it.key + "]" + strings.Repeat(" ", kw-len([]rune(it.key)))
		for i, w := range owlHelpWrap(it.text, 56-kw) {
			if i == 0 {
				fmt.Println("    " + col(k, YLW+B) + "  " + col(w, W))
			} else {
				fmt.Println("    " + strings.Repeat(" ", kw+2) + "  " + col(w, W))
			}
		}
	}
}

func tuiHelp() {
	clear()
	banner()
	rule()
	fmt.Println("  " + col("⬡  Help & Usage — "+APPNAME, B+CY))
	rule()
	owlHelpTitle("WHAT IT DOES")
	owlHelpPara(owlHelpAbout)
	owlHelpTitle("HOW TO USE THE MENU")
	owlHelpPara(owlHelpFlow)
	owlHelpTitle("MENU OPTIONS")
	owlHelpRows(owlHelpMenu)
	owlHelpTitle("TIPS")
	owlHelpRows(owlHelpTips)
	fmt.Println()
	rule()
	fmt.Println("  " + col("Next page: command-line flags & examples", DIM))
	pause()
	clear()
	usage()
	fmt.Println()
	fmt.Println("  " + col("Tip: the same reference is printed by  "+APPNAME+" --help", DIM))
	pause()
}

// ---- OWL house help content + self-test ----
var owlHelpAbout = []string{
	"OTimeline builds a filesystem super-timeline: it walks a directory tree and records each file's MACB times (Modified, Accessed, Changed, Birth) into a single chronological view, the way forensic tools like fls/mactime do. It flags timestamp anomalies (e.g. access before birth, or stomped times) that can indicate anti-forensic tampering.",
	"It reads a tree directly, or parses a Sleuth-Kit bodyfile, and exports the timeline as txt / json (plus bodyfile output). It maps notable patterns to MITRE ATT&CK. Everything is read-only; it never modifies files or timestamps.",
}

var owlHelpFlow = []string{
	"Type the number of an option and press Enter. [1] builds a timeline from a directory you choose; [5] runs a self-contained demo so you can see the output. [H] opens this help, [0] or q quits.",
	"Everything is also available from the command line: --input DIR --format txt|json --output FILE, plus --bodyfile, --list-sources and --list-attck. See page 2.",
}

var owlHelpMenu = []owlHelpItem{
	{"1", "Build timeline from directory: walk a path and summarise the MACB timeline and any anomalies."},
	{"2", "List source types: the artifact/source categories OTimeline recognises."},
	{"3", "Bodyfile field docs: the meaning of each field in a Sleuth-Kit bodyfile line."},
	{"4", "ATT&CK techniques: the MITRE techniques OTimeline maps timeline findings to."},
	{"5", "Run demo: build a timeline over a synthetic temp tree and show the report."},
	{"6", "About / help: this screen and usage information."},
}

var owlHelpTips = []owlHelpItem{
	{"*", "MACB = Modified, Accessed, Changed (metadata), Birth (created). Anomalies between them are the heart of timeline analysis."},
	{"*", "Feed a Sleuth-Kit bodyfile with --input and OTimeline will parse it instead of walking a live tree."},
	{"*", "Use --bodyfile to emit a bodyfile you can post-process with mactime, or --format json for tooling."},
	{"*", "Run --selftest to confirm the directory walk, bodyfile parser and exporters on a known layout."},
}
