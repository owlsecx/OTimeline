// ============================================================
//
//	OTimeline — Filesystem Super-Timeline
//	Author  : khaled.s.haddad
//	Website : owlsec.org
//	Language: Go (stdlib only) — OWL Red/Black Edition
//
// ============================================================
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const VERSION = "2.0.0"

func writeUsageHeader(w io.Writer, extra string) {
	fmt.Fprintf(w, "%s — %s\n", APPNAME, TAGLINE)
	fmt.Fprintf(w, "Author: khaled.s.haddad  |  https://owlsec.org  |  v%s\n\n", VERSION)
	fmt.Fprintf(w, "USAGE:\n  %s [options]\n  %s --demo\n  %s  (no args → interactive TUI)\n\n", APPNAME, APPNAME, APPNAME)
	fmt.Fprintf(w, "COMMON OPTIONS:\n")
	fmt.Fprintf(w, "  -h, --help            Show this help\n")
	fmt.Fprintf(w, "  --version             Print version\n")
	fmt.Fprintf(w, "  --demo                Run self-contained demo with synthetic data\n")
	fmt.Fprintf(w, "  --format FMT          Output format: txt|md|json|csv|sarif|html\n                        (default: from the ending of --output, else txt)\n")
	fmt.Fprintf(w, "  --output FILE         Write report to FILE (default stdout)\n")
	fmt.Fprintf(w, "  --no-color            Disable ANSI colors\n")
	if extra != "" {
		fmt.Fprintf(w, "\nTOOL OPTIONS:\n%s\n", extra)
	}
	fmt.Fprintf(w, "\nEXPORTS: TXT, Markdown, JSON, CSV, SARIF 2.1.0, HTML\n")
	fmt.Fprintf(w, "MITRE ATT&CK tags included on findings where applicable.\n")
	fmt.Fprintf(w, "Grading scale: A+ … F based on finding severity weights.\n")
}

func runDemo() *Report {
	dir, _ := os.MkdirTemp("", "otimeline-demo-*")
	defer os.RemoveAll(dir)
	for i := 0; i < 30; i++ {
		p := filepath.Join(dir, fmt.Sprintf("f-%02d.txt", i))
		_ = os.WriteFile(p, []byte(fmt.Sprintf("demo %d", i)), 0644)
		if i == 5 {
			_ = os.Chtimes(p, time.Now().Add(48*time.Hour), time.Now().Add(48*time.Hour))
		}
	}
	rep, err := buildTimeline(dir)
	if err != nil {
		return newReport(dir)
	}
	return tlToReport(rep)
}

func printHelp() {
	extra := `  --input PATH          Folder to walk, or a Sleuth Kit bodyfile
  --path PATH           Alias for --input
  --list-sources        List timeline source types
  --list-attck          ATT&CK techniques
  --bodyfile            Write bodyfile lines only, to stdout or --output
`
	writeUsageHeader(os.Stdout, extra)
}

func runCLI(args []string) int {
	fs := flag.NewFlagSet(APPNAME, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var showHelp, showVersion, demo, selftest, noColorFlag, listAttck, listSources, bodyfile bool
	var format, output, input string
	fs.BoolVar(&showHelp, "help", false, "")
	fs.BoolVar(&showHelp, "h", false, "")
	fs.BoolVar(&showVersion, "version", false, "")
	fs.BoolVar(&demo, "demo", false, "")
	fs.BoolVar(&selftest, "selftest", false, "")
	fs.BoolVar(&noColorFlag, "no-color", false, "")
	fs.StringVar(&format, "format", "", "")
	fs.StringVar(&output, "output", "", "")
	fs.StringVar(&input, "input", "", "")
	fs.StringVar(&input, "path", "", "")
	fs.BoolVar(&listAttck, "list-attck", false, "")
	fs.BoolVar(&listSources, "list-sources", false, "")
	fs.BoolVar(&bodyfile, "bodyfile", false, "")
	if err := fs.Parse(args); err != nil {
		errMsg(err.Error())
		printHelp()
		return 2
	}
	if noColorFlag {
		noColor = true
	}
	if showHelp {
		printHelp()
		return 0
	}
	if showVersion {
		fmt.Printf("%s %s\n", APPNAME, VERSION)
		return 0
	}
	if selftest {
		return runSelfTest()
	}
	if listAttck {
		table([]string{"ID", "Tactic", "Name"}, attckRows())
		return 0
	}
	if listSources {
		table([]string{"#", "Source", "Note"}, timelineSourceRows())
		return 0
	}
	if demo {
		return deliver(runDemo(), format, output)
	}
	if input == "" {
		printHelp()
		return 2
	}
	rep, err := buildTimeline(input)
	if err != nil {
		errMsg(err.Error())
		return 1
	}
	if bodyfile { // only bodyfile lines, ready for mactime
		var b strings.Builder
		for _, e := range rep.Entries {
			b.WriteString(entryToBodyfile(e) + "\n")
		}
		if output == "" || output == "-" {
			fmt.Print(b.String())
			return 0
		}
		if err := os.WriteFile(output, []byte(b.String()), 0o644); err != nil {
			errMsg(err.Error())
			return 1
		}
		okMsg(fmt.Sprintf("%d lines: %s", len(rep.Entries), output))
		return 0
	}
	return deliver(tlToReport(rep), format, output)
}

func runTUI() {
	for {
		choice := menu(APPNAME+" Main Menu", []string{
			"Build timeline from directory",
			"List source types",
			"Bodyfile field docs",
			"ATT&CK techniques",
			"Run demo",
			"About / help",
		})
		switch strings.ToLower(choice) {
		case "h", "help", "?":
			tuiHelp()
		case "0", "00", "q", "":
			okMsg("Goodbye.")
			return
		case "1":
			p := prompt("directory")
			rep, err := buildTimeline(p)
			if err != nil {
				errMsg(err.Error())
			} else {
				t := tlToReport(rep)
				printReportSummary(t)
				rows := t.Table.Rows
				if len(rows) > 40 {
					rows = rows[len(rows)-40:]
				}
				short := [][]string{}
				for _, row := range rows {
					short = append(short, []string{row[0], row[1], row[2], truncate(row[7], 70)})
				}
				info(fmt.Sprintf("The latest %d of %d events", len(rows), len(t.Table.Rows)))
				table([]string{"Time (UTC)", "MACB", "Size", "Name"}, short)
				if out := prompt("Save report as (.html .csv .json .txt .md, blank: no)"); out != "" {
					deliver(t, "", out)
				}
			}
			pause()
		case "2":
			table([]string{"#", "Source", "Note"}, timelineSourceRows())
			pause()
		case "3":
			table([]string{"#", "Field", "Meaning"}, allBodyfieldDocs())
			pause()
		case "4":
			table([]string{"ID", "Tactic", "Name"}, attckRows())
			pause()
		case "5":
			printReportSummary(runDemo())
			pause()
		case "6":
			printHelp()
			pause()
		default:
			warnMsg("Invalid")
			pause()
		}
	}
}

func main() {
	if len(os.Args) <= 1 {
		runTUI()
		return
	}
	for _, a := range os.Args[1:] {
		if a == "--no-color" {
			noColor = true
		}
	}
	os.Exit(runCLI(os.Args[1:]))
}
