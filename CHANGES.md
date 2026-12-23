# Changes

Begun with v0.0.14; earlier releases are in `release-notes.md` and the `releaseNotes` of their tags in `codemeta.json`.

## v0.0.16 — 2026-12-23

### Added

- `scene`, `location`, `character`, `cast` and `statistics` verbs. They read Fountain, FDX, OSF and Fade In, write text, `-csv` or `-json`, and take `-alias FROM=TO`. `help reports` describes them.

### Fixed

- `characters` dropped names of more than one word, such as `MRS. VOSS`.

### Changed

- `characters` reads every input format, like the reports.
- Requires fountain v1.0.6, fdx v1.0.7 and osf v0.0.12. Some scripts are now read differently (title page, transitions, scene headings, dialogue), and the conversions write different output; see their change logs. `fountain2html` leaves boneyard text out.
- Go 1.27.5 is the minimum version (was 1.27.4).

## v0.0.15 — 2026-12-05

- Updated to the latest released fountain, fdx and osf.

## v0.0.14 — 2026-11-28

### Changed

- **The documentation website is published for the Markdown web**, as opml, cmarkfind and cmarkbrowser are. `website.mak` lists the
  pages by name (`PAGE_ORDER`) and builds an HTML page beside each Markdown page with a `<link rel="alternate"
  type="text/markdown">` to its Markdown, `index.md` (a copy of `README.md`, the page a BonBon browser asks for) and
  `/.well-known/toc.opml`, written by the new `toc.bash`; `.nojekyll` keeps GitHub Pages from hiding it. The manual page, the
  seven help topic pages and the install notes start with YAML front matter so each has a distinct title in the table of contents
  (`scripttool(1)`, `scripttool-fdx(7)`), and the help text starts with the same YAML (it started with a pandoc `%` title block
  that a CommonMark reader shows as text); `-help` and `help TOPIC` output change accordingly. `links-to-html.lua` rewrites
  only links to the site's own pages. `user_manual.md` was titled "fountain user manual" and linked to `index.md`. `site_test.go`
  keeps it so.
- Go 1.27.4 is the minimum version (was 1.27.3): the release is built with 1.27.4, and `check-go-version` requires the minimum to be the highest Go the release is built with.
- **`fdx2osf` and `fdx2fadein` no longer write an empty document** (pull request #5, Dimitris Apostolou). `FdxToOSF` and
  `FdxToFadeIn` built the OSF document and then called `FromFountain` on the fdx document instead of on it. Both now go through
  `fountainToOSF`, like `fountain2osf`.
- **Fade In 5.0.15 opens the `.fadein` files scripttool writes.** It refused them ("The file may be of an incorrect or unknown
  type") for two reasons: `fountainToOSF` left the document type empty (it now starts from `osf.NewOpenScreenplay20()`), and
  the zip entry was named after the output file, where Fade In reads only `document.xml` (all three writers now share
  `writeFadeIn`, which writes the one `document.xml` entry). New tests cover `fdx2osf`, `fdx2fadein`, `fountain2fadein` and
  `osf2fadein`.
- **Requires osf v0.0.10, fountain v1.0.4 and fdx v1.0.5** (were v0.0.9, v1.0.3 and v1.0.4).
- **The command follows the workspace command line conventions.** Exit codes: 2 for a bad command line (an unknown verb, a
  missing FadeIn name, a surplus argument), 65 for input that is not the expected format, 66 for a missing input, 73 for an
  output that cannot be created, 74 for a read or write failure, 77 for a permission refusal. Before, every failure exited 1,
  and `fadein2yaml` with no input succeeded silently. The output file is created only after the conversion succeeds. `-h`, `-l`
  and `-v` join the long spellings; errors are one line on standard error led by the program name. A script that tested for
  exit status 1 must test for non-zero. Tested through the built binary in `cmd/scripttool/main_test.go`.
- **Release tooling.** The Makefile gained `check-go-version` and a clean, pushed-commit check before a release; the armv7l
  target, `snap/` and the Snap Store badge are gone; the generated `man/` directory is no longer tracked; `release.bash` and
  `release.ps1` resume an interrupted draft release. `release.ps1` has not been run.
- **The licence is the GNU Affero General Public License, version 3 or (at your option) any later version, throughout.** The
  headers of `scripttool.go`, `convertions.go`, `scripttool_test.go` and `cmd/scripttool/main.go` still carried the BSD
  2-Clause text; they now carry the AGPL notice.
