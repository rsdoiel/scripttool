package scripttool

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

/** ErrUsage marks an error as a mistake in the command line: nothing was
 * attempted. cmd/scripttool exits with status 2 for it (workspace DR-0003).
 *
 * Example:
 *   err := fmt.Errorf("%w: unknown help topic", ErrUsage)
 *   errors.Is(err, ErrUsage) // true
 */
var ErrUsage = errors.New("usage")

/** HelpTopic is one page of the help system. Text is Pandoc man page source,
 * so "scripttool help TOPIC" can be redirected to scripttool-TOPIC.7.md.
 *
 * Fields:
 *   Name (string) — the word typed after "help", lower case
 *   Summary (string) — one line shown by "help index"
 *   Text (string) — Markdown; {app_name} and {version} are substituted
 *
 * Example:
 *   topic := HelpTopic{Name: "demo", Summary: "a demo", Text: "# NAME\n\ndemo"}
 */
type HelpTopic struct {
	Name    string
	Summary string
	Text    string
}

/** HelpTopics lists every topic "scripttool help index" shows, in the order
 * shown. The Makefile generates one scripttool-TOPIC.7.md from each.
 *
 * Example:
 *   for _, t := range HelpTopics { fmt.Println(t.Name) }
 */
var HelpTopics = []HelpTopic{
	{"fadein", "convert from FadeIn files", `---
title: {app_name}-fadein
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-fadein - converting from FadeIn files

# SYNOPSIS

{app_name} VERB FILENAME.fadein [OUTPUT_FILENAME]

# DESCRIPTION

A FadeIn file is a zipped XML document, so it cannot be read from standard
input. The input filename is required for these verbs.

fadein2fdx
: to Final Draft XML

fadein2fountain
: to Fountain

fadein2json
: to JSON

fadein2yaml
: to YAML

fadein2osf
: to Open Screenplay Format 2.0

# EXAMPLES

~~~shell
    {app_name} fadein2fountain screenplay.fadein screenplay.fountain
~~~
`},
	{"fdx", "convert from Final Draft XML", `---
title: {app_name}-fdx
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-fdx - converting from Final Draft XML

# SYNOPSIS

{app_name} VERB [INPUT_FILENAME] [OUTPUT_FILENAME]

# DESCRIPTION

Without an input filename these verbs read standard input and write
standard output.

fdx2fadein
: to FadeIn. The output filename is required.

fdx2fountain
: to Fountain. A scene number becomes a trailing #12A# in the scene heading.

fdx2json
: to JSON

fdx2yaml
: to YAML

fdx2osf
: to Open Screenplay Format 2.0

To write Final Draft XML use fountain2fdx, osf2fdx or fadein2fdx.

# EXAMPLES

~~~shell
    {app_name} fdx2fountain screenplay.fdx screenplay.fountain
~~~
`},
	{"osf", "convert from Open Screenplay Format", `---
title: {app_name}-osf
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-osf - converting from Open Screenplay Format 2.0

# SYNOPSIS

{app_name} VERB [INPUT_FILENAME] [OUTPUT_FILENAME]

# DESCRIPTION

Without an input filename these verbs read standard input and write
standard output. Open Screenplay Format keeps no per-scene number.

osf2fadein
: to FadeIn. The output filename is required.

osf2fdx
: to Final Draft XML

osf2fountain
: to Fountain

osf2json
: to JSON

osf2yaml
: to YAML

# EXAMPLES

~~~shell
    {app_name} osf2fountain screenplay.osf screenplay.fountain
~~~
`},
	{"fountain", "convert, format and render Fountain text", `---
title: {app_name}-fountain
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-fountain - converting, formatting and rendering Fountain

# SYNOPSIS

{app_name} VERB [OPTIONS] [INPUT_FILENAME] [OUTPUT_FILENAME]

# DESCRIPTION

Without an input filename these verbs read standard input and write
standard output.

fountain2fadein
: to FadeIn. The output filename is required.

fountain2fdx
: to Final Draft XML. A trailing #12A# in a scene heading becomes the scene's
  Number attribute.

fountain2osf
: to Open Screenplay Format 2.0

fountain2json
: to JSON

fountain2yaml
: to YAML

fountain2fountain
: parse and write the document back out as Fountain

fountainfmt
: pretty print a Fountain document; see the options topic for -notes,
  -synopsis, -section and -width

fountain2html
: Fountain scrippets HTML; see the options topic for -html, -inline-css
  and -link-css

# EXAMPLES

~~~shell
    {app_name} fountain2fdx screenplay.fountain screenplay.fdx
    {app_name} fountainfmt -width 60 screenplay.fountain
~~~
`},
	{"characters", "list the characters in a Fountain file", `---
title: {app_name}-characters
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-characters - list the characters in a Fountain file

# SYNOPSIS

{app_name} characters [-alpha] [-alias FROM=TO] [INPUT_FILENAME]

# DESCRIPTION

Lists the speaking characters, one per line, in order of first appearance;
-alpha sorts them by name instead. The input format follows the file name,
as for the other reports; see the reports topic.

# EXAMPLES

~~~shell
    {app_name} characters screenplay.fountain
    {app_name} characters -alpha screenplay.fountain
~~~
`},
	{"reports", "report on scenes, locations, characters and counts", `---
title: {app_name}-reports
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-reports - report on a screenplay

# SYNOPSIS

{app_name} scene [OPTIONS] [INPUT_FILENAME]

{app_name} location [OPTIONS] [INPUT_FILENAME]

{app_name} character [OPTIONS] NAME [INPUT_FILENAME]

{app_name} cast [OPTIONS] [INPUT_FILENAME]

{app_name} statistics [OPTIONS] [INPUT_FILENAME]

# DESCRIPTION

The input format follows the file name: .fdx, .osf or .fadein, and Fountain
for anything else, including standard input.

scene
: each scene's number, interior or exterior, location, time of day, length
  and characters

location
: each location and how often it appears in scene headings

character
: one character's scenes and dialogue

cast
: every speaking character with scenes, speeches, words and locations

statistics
: word, element, scene and character counts

Scene numbers are the script's own. In a script with some numbers an
unnumbered scene shows "-"; a script with none is counted from 1.

Character names ignore case and extensions such as (V.O.) and (CONT'D).
Different names stay different unless joined with -alias. A character is
listed for a scene when they speak in it, or when they are named in its
action and speak elsewhere in the script.

Page lengths are estimates in eighths of a page: 55 lines to a page, action
wrapped at 60 characters, dialogue at 35 and parentheticals at 25.

# OPTIONS

-json
: write JSON

-csv
: write CSV; for character, one row for each speech

-alias FROM=TO
: report the name FROM as TO; may be repeated

-alpha
: order by name (location, cast and characters)

-i FILENAME
: input filename

-o FILENAME
: output filename

# EXIT STATUS

0 on success, 1 when the named character is not in the script, 2 for a
command line mistake, 65 for input that can not be read as its format, 66
for a missing input file.

# EXAMPLES

~~~shell
    {app_name} scene screenplay.fountain
    {app_name} location -csv screenplay.fdx locations.csv
    {app_name} character "Mrs. Voss" screenplay.fadein
    {app_name} cast -alias "TEX'S VOICE=TEX" screenplay.osf
~~~
`},
	{"options", "options that follow a verb", `---
title: {app_name}-options
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-options - options that follow a verb

# SYNOPSIS

{app_name} VERB [OPTIONS] [INPUT_FILENAME] [OUTPUT_FILENAME]

# DESCRIPTION

-i FILENAME
: input filename

-o FILENAME
: output filename

-notes
: include notes in output

-synopsis
: include synopsis in output

-section
: include section headings in output

-width N
: maximum line width

-html
: output a full HTML page

-inline-css
: include inline CSS (with -html)

-link-css
: include a CSS link (with -html)

-pretty
: pretty print output

-alpha
: sort a character list alphabetically

A filename of - means standard input or standard output.
`},
	{"examples", "worked examples", `---
title: {app_name}-examples
section: 7
header: user manual
footer: "{app_name} {version}"
author: R. S. Doiel
---

# NAME

{app_name}-examples - worked examples

# EXAMPLES

Convert screenplay.fdx to screenplay.fountain, two ways.

~~~shell
    {app_name} fdx2fountain screenplay.fdx screenplay.fountain
    {app_name} fdx2fountain -i screenplay.fdx -o screenplay.fountain
~~~

Read standard input and write standard output.

~~~shell
    cat screenplay.fountain | {app_name} fountain2fdx >screenplay.fdx
~~~

List the characters in order of appearance, then alphabetically.

~~~shell
    {app_name} characters screenplay.fountain
    {app_name} characters -alpha screenplay.fountain
~~~
`},
}

/** HelpIndex returns the text "help index" prints: one line per topic, the
 * topic name first, then its summary, so a script can read the first word.
 *
 * Parameters:
 *   appName (string) — the program name (kept for symmetry with the other
 *   help functions; the index itself does not print it)
 *
 * Returns:
 *   string — the index, ending in a newline
 *
 * Example:
 *   fmt.Print(HelpIndex("scripttool"))
 */
func HelpIndex(appName string) string {
	_ = appName
	var b strings.Builder
	for _, t := range HelpTopics {
		fmt.Fprintf(&b, "%-12s %s\n", t.Name, t.Summary)
	}
	return b.String()
}

/** RunHelp writes the manual, the index or one topic to out.
 *
 * Parameters:
 *   out (io.Writer) — where the help text goes
 *   appName (string) — the program name substituted into the text
 *   args ([]string) — what followed "help": nothing, "index" or a topic name
 *
 * Returns:
 *   error — nil on success; wraps ErrUsage for an unknown topic or more than
 *   one argument
 *
 * Example:
 *   err := RunHelp(os.Stdout, "scripttool", []string{"index"})
 */
func RunHelp(out io.Writer, appName string, args []string) error {
	switch len(args) {
	case 0:
		_, err := fmt.Fprintln(out, FmtCliText(HelpText, appName, "help", Version))
		return err
	case 1:
		name := strings.ToLower(strings.TrimSpace(args[0]))
		if name == "index" {
			_, err := fmt.Fprint(out, HelpIndex(appName))
			return err
		}
		for _, t := range HelpTopics {
			if t.Name == name {
				_, err := fmt.Fprint(out, FmtCliText(t.Text, appName, "help", Version))
				return err
			}
		}
		return fmt.Errorf("%w: unknown help topic %q, run '%s help index' for the list", ErrUsage, args[0], appName)
	default:
		return fmt.Errorf("%w: help takes at most one topic, got %d; run '%s help index' for the list", ErrUsage, len(args), appName)
	}
}
