<h1 align="center">🦉 OTimeline</h1>

<p align="center"><b>Filesystem Super-Timeline</b><br/>
walk · bodyfile · MACB · temporal anomalies · ATT&CK · grade</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000" alt="Platform Linux"/>
  <img src="https://img.shields.io/badge/Category-OForensics-0a0a0a?style=flat-square&labelColor=b30000" alt="Category OForensics"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0--only-0a0a0a?style=flat-square&labelColor=b30000" alt="License GPL-3.0-only"/>
  <img src="https://img.shields.io/badge/Go-1.22%2B-0a0a0a?style=flat-square&labelColor=b30000" alt="Go 1.22+"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000" alt="OwlSec Toolkit"/>
  <img src="https://img.shields.io/badge/Version-1.0-0a0a0a?style=flat-square&labelColor=b30000" alt="Version 1.0"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OTimeline/releases/tag/v1.0"><b>⬇️ Download v1.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Build timelines only from filesystem images and hosts you are authorised to analyse. Unauthorised use is illegal.

---

## 📌 Overview

> 🔓 **OTimeline is fully open source.** The complete source code is published in
> this repository under the GNU GPL-3.0. Nothing is hidden: read it, build it, audit it.

A timeline is where a filesystem tells you what happened and when. OTimeline walks a directory tree, records each file's MACB times into the classic **bodyfile** format, and builds the super-timeline from it — then looks for the things that shouldn't be there: a future `mtime`, timestamps that disagree with each other, the quiet signatures of timestomping. Findings come graded and tagged to MITRE ATT&CK, and it carries a reference for the bodyfile fields, the common timeline source types, and the Windows USN reason codes, so you don't have to keep the cheat-sheet in another window.

---

## 💭 Why I built this

Super-timelines from multiple filesystem sources were a mess of scripts. I wanted one offline builder that merges, grades and exports a readable timeline for the report. That is OTimeline.

— Khaled.s.Haddad

---

## ✨ Features

- **Filesystem super-timeline** from authorised images and hosts
- **Merge / grade / export** for report-ready output
- Reference material and ATT&CK notes
- txt / md / json / SARIF reports
- Interactive menu, demo and built-in self-test
- Standard library only — one static binary, fully offline

---

## ⚙️ Requirements

- **Linux**
- From source: Go 1.22 or newer (standard library only)

---

## 📥 Install / Download

**Prebuilt Linux x86-64 binary** — download `OTimeline` from the
[v1.0 release](https://github.com/owlsecx/OTimeline/releases/tag/v1.0):

```bash
chmod +x OTimeline
./OTimeline
```

**From source:**

```bash
git clone https://github.com/owlsecx/OTimeline.git
cd OTimeline
go build -o OTimeline .
./OTimeline
# or install it into your Go bin directory:
go install github.com/owlsecx/OTimeline@latest
```

---

## 🚀 Usage

```bash
# walk a tree and get the graded findings report
OTimeline --input /mnt/evidence

# emit raw bodyfile lines (feed another tool, or diff later)
OTimeline --input /mnt/evidence --bodyfile --format txt

# machine-readable, for a case file or a pipeline
OTimeline --input /mnt/evidence --format json --output timeline.json

# SARIF for a dashboard
OTimeline --input /mnt/evidence --format sarif --output timeline.sarif

# synthetic walkthrough, no evidence needed
OTimeline --demo
```

Run `OTimeline` with no flags for the interactive menu. `--help` lists every flag.

---

## 🗂️ Project layout

```
main.go       flags, CLI / TUI dispatch and the demo
ui.go         colours, banner, prompts and tables
report.go     finding model, grading and TXT/MD/JSON/CSV/SARIF export
timeline.go   the tree walk, bodyfile I/O, windowing and anomaly detection
reference.go  bodyfile-field docs, timeline sources and USN reason codes
mitre.go      ATT&CK technique reference
util.go       hashing, entropy, little-endian readers and FILETIME helpers
help.go       in-app help pages
selftest.go   round-trip and parser self-tests
```

---

## 🔍 Transparency

OTimeline is fully open source: the complete code is in this repository, so you can
read exactly what it does. **No telemetry, no analytics, no licence check-in.**
It uses only the Go standard library. Verify it yourself — read the source.

Release signing, GPL compliance and vulnerability reporting:
[**TRUST.md**](https://github.com/owlsecx/owl-os/blob/main/TRUST.md)

---

## 🤝 Feedback and security

Report suspected vulnerabilities privately to **team@owlsec.org**. See the [security policy](https://github.com/owlsecx/owl-os/blob/main/SECURITY.md).

For non-security bugs and suggestions, [open an issue](https://github.com/owlsecx/OTimeline/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

This tool is part of the [OwlSec collection](https://github.com/owlsecx/owl-os#tools) of 313 open-source tools. [Owl OS 1.0 Security Core](https://owlsec.org) includes 275+ original tools and 100+ industry-standard tools.

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0 only](LICENSE) (SPDX: `GPL-3.0-only`).
