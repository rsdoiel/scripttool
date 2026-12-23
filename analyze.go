// Copyright (C) 2026 R. S. Doiel
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package scripttool

// analyze.go breaks a screenplay into scenes, speeches and word counts, the
// one model every report reads.

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/rsdoiel/fdx"
	"github.com/rsdoiel/fountain"
	"github.com/rsdoiel/osf"
)

// The page layout the length estimate assumes.
const (
	linesPerPage       = 55
	actionWidth        = 60
	dialogueWidth      = 35
	parentheticalWidth = 25
)

// Speech is one turn of one or more characters.
type Speech struct {
	Characters     []string `json:"characters"`
	Parentheticals []string `json:"parentheticals,omitempty"`
	Text           string   `json:"text"`
	Words          int      `json:"words"`
}

// Scene is one scene heading and everything up to the next one.
type Scene struct {
	// Number is the writer's scene number, "-" for an unnumbered scene in a
	// numbered script, or the running count when the script has none.
	Number   string `json:"number"`
	Heading  string `json:"heading"`
	IntExt   string `json:"int_ext"`
	Location string `json:"location"`
	Time     string `json:"time"`
	// Speakers have dialogue here. Mentioned are characters who speak
	// somewhere in the script and are only named in this scene's action.
	Speakers  []string  `json:"speakers"`
	Mentioned []string  `json:"mentioned"`
	Speeches  []*Speech `json:"speeches,omitempty"`
	Words     int       `json:"words"`
	Lines     int       `json:"lines"`
	Eighths   int       `json:"eighths"`

	action []string
}

// Characters returns the speakers followed by the mentioned characters.
func (s *Scene) Characters() []string {
	return append(slices.Clone(s.Speakers), s.Mentioned...)
}

// Script is the breakdown of a screenplay.
type Script struct {
	Scenes []*Scene
	// Names are the speaking characters in order of first appearance.
	Names []string
	// Elements counts script elements by type name.
	Elements map[string]int
	// Word counts and estimated lines for the whole script, including
	// anything before the first scene heading.
	Words, DialogueWords, ActionWords, Lines int
	aliases                                  map[string]string
}

var (
	reExtension  = regexp.MustCompile(`\([^)]*\)`)
	reNameJoin   = regexp.MustCompile(`\s*(?:&|,| AND )\s*`)
	reNameSuffix = regexp.MustCompile(`, *(JR|SR|II|III|IV)\b`)
	reInlineNote = regexp.MustCompile(`\[\[.*?\]\]`)
	reTimeSep    = regexp.MustCompile(`\s+(?:-+|–|—)\s+`)
	reIntExt     = regexp.MustCompile(`^(INT\.?/EXT|EXT\.?/INT|I/E|INT|EXT|EST)[./ ]+`)
)

// normalizeName upper cases a single name and tidies its spacing.
func normalizeName(name string) string {
	name = strings.ReplaceAll(strings.ToUpper(name), "’", "'")
	return strings.Join(strings.Fields(name), " ")
}

// characterNames turns a character cue into the names speaking: extensions
// such as (V.O.) are removed and joined names are split.
func characterNames(cue string, aliases map[string]string) []string {
	cue = strings.TrimPrefix(strings.TrimSpace(cue), "@")
	cue = strings.TrimSuffix(strings.TrimSpace(reExtension.ReplaceAllString(cue, "")), "^")
	// Keep "HAM, JR." in one piece.
	cue = reNameSuffix.ReplaceAllString(normalizeName(cue), "\x00$1")
	var names []string
	for _, name := range reNameJoin.Split(cue, -1) {
		name = normalizeName(strings.ReplaceAll(name, "\x00", ", "))
		if alias, ok := aliases[name]; ok {
			name = alias
		}
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// parseHeading splits a heading such as "INT. KITCHEN - DAY".
func parseHeading(heading string) (intExt, location, time string) {
	rest := strings.ToUpper(strings.TrimSpace(heading))
	if m := reIntExt.FindStringSubmatch(rest); m != nil {
		intExt = strings.ReplaceAll(m[1], ".", "")
		if intExt == "EXT/INT" || intExt == "I/E" {
			intExt = "INT/EXT"
		}
		rest = rest[len(m[0]):]
	}
	if seps := reTimeSep.FindAllStringIndex(rest, -1); len(seps) > 0 {
		last := seps[len(seps)-1]
		rest, time = rest[:last[0]], rest[last[1]:]
	}
	return intExt, strings.TrimSpace(rest), strings.TrimSpace(time)
}

// isSceneStart excludes the lines fountain types as headings that do not
// start a scene.
func isSceneStart(heading string) bool {
	switch strings.ToUpper(strings.TrimSpace(heading)) {
	case "FADE IN:", "THE END", "THE END.", "LA FIN", "LA FIN.":
		return false
	}
	return true
}

func countWords(s string) int {
	n := 0
	for _, word := range strings.Fields(s) {
		if strings.IndexFunc(word, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

// wrappedLines is how many page lines s takes at width characters.
func wrappedLines(s string, width int) int {
	total := 0
	for _, line := range strings.Split(s, "\n") {
		lines, used := 1, 0
		for _, word := range strings.Fields(line) {
			n := len([]rune(word))
			switch {
			case used == 0:
				used = n
			case used+1+n <= width:
				used += 1 + n
			default:
				lines, used = lines+1, n
			}
		}
		total += lines
	}
	return total
}

// Eighths converts page lines to eighths of a page, rounding up.
func Eighths(lines int) int {
	return (lines*8 + linesPerPage - 1) / linesPerPage
}

// FormatEighths writes eighths the way production breakdowns do: "1 3/8".
func FormatEighths(n int) string {
	pages, rest := n/8, n%8
	switch {
	case rest == 0:
		return strconv.Itoa(pages)
	case pages == 0:
		return strconv.Itoa(rest) + "/8"
	}
	return strconv.Itoa(pages) + " " + strconv.Itoa(rest) + "/8"
}

/** Analyze breaks Fountain text into scenes, speeches and counts.
 *
 * Parameters:
 *   src ([]byte) — a Fountain document
 *   aliases (map[string]string) — names to report as another name; may be nil
 *
 * Returns:
 *   *Script — the breakdown
 *   error — from parsing
 *
 * Example:
 *   script, err := Analyze(src, map[string]string{"MRS. LAMPERT": "REGGIE"})
 */
func Analyze(src []byte, aliases map[string]string) (*Script, error) {
	doc, err := fountain.Parse(src)
	if err != nil {
		return nil, err
	}
	script := &Script{Elements: map[string]int{}, aliases: map[string]string{}}
	for from, to := range aliases {
		script.aliases[normalizeName(from)] = normalizeName(to)
	}
	var (
		scene    *Scene
		speech   *Speech
		cue      []string
		numbered bool
		ended    bool
	)
	addLines := func(n int) {
		script.Lines += n
		if scene != nil {
			scene.Lines += n
		}
	}
	addWords := func(n int) {
		script.Words += n
		if scene != nil {
			scene.Words += n
		}
	}
	// speaking returns the current speech, opening one for the last cue.
	speaking := func() *Speech {
		if speech == nil {
			speech = &Speech{Characters: cue}
			if scene != nil {
				scene.Speeches = append(scene.Speeches, speech)
				for _, name := range cue {
					if !slices.Contains(scene.Speakers, name) {
						scene.Speakers = append(scene.Speakers, name)
					}
				}
			}
			for _, name := range cue {
				if !slices.Contains(script.Names, name) {
					script.Names = append(script.Names, name)
				}
			}
		}
		return speech
	}
	for _, e := range doc.Elements {
		text := strings.TrimSpace(reInlineNote.ReplaceAllString(e.PlainContent(), ""))
		switch e.Type {
		case fountain.EmptyType:
			speech, cue = nil, nil
			continue
		case fountain.NoteType, fountain.BoneyardType, fountain.SectionType, fountain.SynopsisType, fountain.PageFeed:
			continue
		}
		if text == "" || ended {
			continue
		}
		switch e.Type {
		case fountain.SceneHeadingType:
			speech, cue = nil, nil
			if !isSceneStart(text) {
				ended = strings.HasPrefix(strings.ToUpper(text), "THE END") || strings.HasPrefix(strings.ToUpper(text), "LA FIN")
				script.ActionWords += countWords(text)
				addWords(countWords(text))
				addLines(wrappedLines(text, actionWidth) + 1)
				continue
			}
			if e.SceneNumber != "" {
				numbered = true
				text = strings.TrimSpace(strings.TrimSuffix(text, "#"+e.SceneNumber+"#"))
			}
			scene = &Scene{Number: e.SceneNumber, Heading: strings.ToUpper(text)}
			scene.IntExt, scene.Location, scene.Time = parseHeading(text)
			script.Scenes = append(script.Scenes, scene)
			script.Elements[e.TypeName()]++
			addWords(countWords(text))
			addLines(wrappedLines(text, actionWidth) + 1)
		case fountain.CharacterType:
			speech, cue = nil, characterNames(text, script.aliases)
			script.Elements[e.TypeName()]++
			addLines(1)
		case fountain.ParentheticalType:
			s := speaking()
			s.Parentheticals = append(s.Parentheticals, text)
			script.Elements[e.TypeName()]++
			addWords(countWords(text))
			addLines(wrappedLines(text, parentheticalWidth))
		case fountain.DialogueType:
			s := speaking()
			s.Text = strings.TrimSpace(s.Text + "\n" + text)
			n := countWords(text)
			s.Words += n
			script.DialogueWords += n
			script.Elements[e.TypeName()]++
			addWords(n)
			// The blank line after the speech.
			addLines(wrappedLines(text, dialogueWidth) + 1)
		default:
			n := countWords(text)
			script.Elements[e.TypeName()]++
			addWords(n)
			addLines(wrappedLines(text, actionWidth) + 1)
			if e.Type == fountain.ActionType {
				script.ActionWords += n
				if scene != nil {
					scene.action = append(scene.action, text)
				}
			}
		}
	}
	script.finish(numbered)
	return script, nil
}

// finish numbers the scenes and finds the characters named in action.
func (script *Script) finish(numbered bool) {
	// Every name and alias that can appear in action, with the name it
	// stands for, as written in capitals or capitalised.
	spellings := map[string]string{}
	for _, name := range script.Names {
		spellings[name] = name
	}
	for from, to := range script.aliases {
		if slices.Contains(script.Names, to) {
			spellings[from] = to
		}
	}
	patterns := map[string]*regexp.Regexp{}
	for spelling := range spellings {
		words := strings.Fields(strings.ToLower(spelling))
		for i, w := range words {
			r := []rune(w)
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
		patterns[spelling] = regexp.MustCompile(`(?:^|[^\p{L}\p{N}'])(?:` + regexp.QuoteMeta(spelling) + `|` +
			regexp.QuoteMeta(strings.Join(words, " ")) + `)(?:$|[^\p{L}\p{N}]|'[sS])`)
	}
	ordered := make([]string, 0, len(spellings))
	for spelling := range spellings {
		ordered = append(ordered, spelling)
	}
	slices.Sort(ordered)
	for i, scene := range script.Scenes {
		if scene.Number == "" {
			if numbered {
				scene.Number = "-"
			} else {
				scene.Number = strconv.Itoa(i + 1)
			}
		}
		scene.Eighths = max(1, Eighths(scene.Lines))
		action := strings.ReplaceAll(strings.Join(scene.action, "\n"), "’", "'")
		for _, spelling := range ordered {
			name := spellings[spelling]
			if !slices.Contains(scene.Speakers, name) && !slices.Contains(scene.Mentioned, name) && patterns[spelling].MatchString(action) {
				scene.Mentioned = append(scene.Mentioned, name)
			}
		}
	}
}

/** toFountain reads a screenplay as Fountain text, choosing the format by the
 * file name's extension: .fdx, .osf, .fadein, anything else is Fountain.
 * Title pages of the other formats are left out: they have no Fountain keys,
 * so they would read as script.
 */
func toFountain(name string, in io.Reader) ([]byte, error) {
	var buf bytes.Buffer
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".fadein" {
		if err := FadeInToOSF(name, &buf); err != nil {
			return nil, err
		}
		return osfText(buf.Bytes())
	}
	src, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	switch ext {
	case ".osf":
		return osfText(src)
	case ".fdx":
		doc, err := fdx.Parse(src)
		if err != nil {
			return nil, err
		}
		doc.TitlePage = nil
		return []byte(doc.String()), nil
	}
	return src, nil
}

func osfText(src []byte) ([]byte, error) {
	doc, err := osf.Parse(src)
	if err != nil {
		return nil, err
	}
	doc.TitlePage = nil
	return []byte(doc.String()), nil
}

/** LoadScript analyzes a screenplay in any supported format.
 *
 * Parameters:
 *   name (string) — the file name, which picks the format; "" or "-" reads in as Fountain
 *   in (io.Reader) — the content; nil to open name. A .fadein file is always opened by name
 *   aliases (map[string]string) — see Analyze
 *
 * Returns:
 *   *Script — the breakdown
 *   error — from reading or converting
 *
 * Example:
 *   script, err := LoadScript("screenplay.fdx", nil, nil)
 */
func LoadScript(name string, in io.Reader, aliases map[string]string) (*Script, error) {
	if in == nil && strings.ToLower(filepath.Ext(name)) != ".fadein" {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		in = f
	}
	src, err := toFountain(name, in)
	if err != nil {
		return nil, err
	}
	return Analyze(src, aliases)
}
