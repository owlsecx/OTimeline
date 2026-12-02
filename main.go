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
	fmt.Fprintf(w, "  --format FMT          Output format: txt|md|json|csv|sarif (default txt)\n")
	fmt.Fprintf(w, "  --output FILE         Write report to FILE (default stdout)\n")
	fmt.Fprintf(w, "  --no-color            Disable ANSI colors\n")
	if extra != "" {
		fmt.Fprintf(w, "\nTOOL OPTIONS:\n%s\n", extra)
	}
	fmt.Fprintf(w, "\nEXPORTS: TXT, Markdown, JSON, CSV, SARIF 2.1.0\n")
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
	rep, _ := walkTimeline(dir, 1000)
	// also emit bodyfile sample
	var bf strings.Builder
	for _, e := range rep.Entries {
		bf.WriteString(entryToBodyfile(e) + "\n")
	}
	_ = bf
	return tlToReport(rep)
}

func runToolAction(format, output, input string) int {
	if input == "" {
		printHelp()
		return 2
	}
	rep, err := walkTimeline(input, 5000)
	if err != nil {
		errMsg(err.Error())
		return 1
	}
	r := tlToReport(rep)
	_ = exportReport(r, format, output)
	printReportSummary(r)
	return 0
}

func printHelp() {
	extra := `  --input PATH          Directory to walk for timeline
  --path PATH           Alias for --input
  --list-sources        List timeline source types
  --list-attck          ATT&CK techniques
  --bodyfile            Emit bodyfile lines to stdout (with --format txt)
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
	fs.StringVar(&format, "format", "txt", "")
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
		r := runDemo()
		_ = exportReport(r, format, output)
		printReportSummary(r)
		return 0
	}
	if input == "" {
		printHelp()
		return 2
	}
	rep, err := walkTimeline(input, 5000)
	if err != nil {
		errMsg(err.Error())
		return 1
	}
	if bodyfile {
		for _, e := range rep.Entries {
			fmt.Println(entryToBodyfile(e))
		}
	}
	r := tlToReport(rep)
	_ = exportReport(r, format, output)
	printReportSummary(r)
	return 0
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
			rep, err := walkTimeline(p, 2000)
			if err != nil {
				errMsg(err.Error())
			} else {
				printReportSummary(tlToReport(rep))
			}
			pause()
		case "2":
			table([]string{"#", "Source", "Note"}, timelineSourceRows())
			pause()
		case "3":
			rows := [][]string{}
			for _, d := range allBodyfieldDocs() {
				rows = append(rows, []string{d})
			}
			table([]string{"Field"}, rows)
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

func usage() { printHelp() }
