{
    "scripttool": "A program for converting screen play formats"
}

Action Items
============

Bugs
----

- [x] fountain parser is miss-identifying some elements as character when they are things like scene headings. This should up in JSON output and characters report, see testdata/sample-07.fountain for example of bug
    - `scripttool fountain2json testdata/sample-07.fountain`
    - `scripttool characters testdata/sample-07.fountain`
    + Checked 2026-12-23 with the unreleased fountain 1.0.6: `characters testdata/sample-07.fountain` listed no headings, but dropped most multi word names; with that fixed it lists 49. Needs fountain 1.0.6 in go.mod.


Next
----

+ [x] fountain2html
+ [x] fountain2json
+ [x] fountain2fdx (Fountain to Final Draft XML)
+ [x] fountain2osf (Fountain to Open Screenplay Format 1.2,2.0)
+ [x] fdx2fountain (build on fdx2txt in [fdx](https://github.com/rsdoiel/fdx), handle TitlePage better)
+ [x] fdx2osf (Final Draft XML to Open Screenplay Format 1.2,2.0 XML)
+ [x] osf2fdx (Open Screenplay Format 1.2,2.0 XML to Final Draft XML)
+ [x] osf2fountain (Open Screenplay Format 1.2,2.0 XML to Fountain) 
+ [x] fountain2fadein, fadein2fountain
+ [ ] edit (simple line oriented editor with colorization for Fountain/Markdown)
    + auto-convert to/fountain on open
    + auto-convert from fountain to origin version on save
    + timed-autosave
    + backup original files
+ [ ] headings - report the headings as a outline
+ [ ] scenes  - report the number of scenes, order and estimate time
+ [ ] lines - report line count
+ [ ] words - report word count
+ [ ] character - report character count
+ [ ] outline (OPML) to scenes/chapters
+ [ ] notes, sections and synopsis
+ [ ] eprints like metadata for the script
+ [ ] Story timeline (using stn) for temporal story outlines
+ [ ] Scene beat report, summaries per scene happenings (who speaks, description, estimated running time)
+ [ ] Search/indexing for script and related assets


Someday, Maybe
--------------

+ [ ] GUI for managing a screenplay project (like Scrivener but GTK based so as can running under Linux)
+ [ ] PDF generation from various formats (possibly via Pandoc)
+ [ ] write and fountain2html, fdx2html, osf2html, fadein2html using [scrippets](https://fountain.io/scrippets) approach
+ [ ] Create a fountain text to speech script reader
    + [ ] Should support configuration for assigning voices to different characters
+ [ ] fountain2trelby
+ [ ] osf2trelby
+ [ ] fdx2trelby
+ [ ] trelby2fdx
+ [ ] trelby2fountain
+ [ ] trelby2osf

Reference Links
---------------

+ [gofpdf](https://github.com/jung-kurt/gofpdf) - Kurt Jung's Go implementation of fpdf
+ [Fountain](https://fountain.io)
+ [Open Screenplay Format 2.0](https://sourceforge.net/projects/openscrfmt/)
+ [Open Screenplay Format 2.1](https://github.com/severdia/Open-Screenplay-Format)
+ [Screenbox HTML and CSS](https://johnaugust.com/2004/screenbox) is some CSS for marking up HTML classes hand presenting a script section in an HTML page
+ [scrippets Wordpress Plugin](https://wordpress.org/plugins/wp-scrippets/), scrippets.org website appears gone.


## Modernization (2026-11-16)

To match the workspace standard (knowledge and opml are the models; Go 1.27.3 across repositories). Do one repository at a time; run the tests and `make -n release` after each step.

- [x] Makefile: add `check-go-version` (go.mod, codemeta.json and the Go in use agree); `check-release` calls it.
- [x] Drop the armv7l target and 32-bit Pi wording (dropped 2026-10-27).
- [x] Remove `snap/`; the curl installer is the install route.
- [x] release.ps1: take knowledge's (existing-draft check, checksums).
- [x] DR-0003 exit codes (2, 65, 66, 73, 74, 77) with `ExitError` and `ExitCode`, the output created only after the conversion succeeds, an unknown verb or a missing FadeIn name is a usage error (`fadein2yaml` with no input no longer succeeds silently), `-h`, `-l` and `-v` spellings, messages led by the program name; tested through the built binary (`cmd/scripttool/main_test.go`). Unreleased.

## Reports (2026-12-23)

- [x] `scene`, `location`, `character`, `cast` and `statistics` verbs; `characters` keeps multi word names, which it dropped before.
- [ ] Release **fountain** 1.0.6, **fdx** 1.0.7 and **osf** 0.0.12 first, then require them in go.mod: the reports do not build against fountain 1.0.5.
- [ ] Compare estimated page lengths with Final Draft or Fade In.
