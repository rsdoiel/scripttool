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

// report.go writes the scene, location, character, cast and statistics
// reports as text, CSV or JSON.

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
)

// ReportOptions chooses how a report is written. Format is "", "csv" or
// "json". Character names the subject of the character report.
type ReportOptions struct {
	Format    string
	Character string
	Alpha     bool
}

// table is a report's rows, for text and CSV.
type table struct {
	header []string
	rows   [][]string
}

func (t *table) add(cells ...any) {
	row := make([]string, len(cells))
	for i, c := range cells {
		switch v := c.(type) {
		case []string:
			row[i] = strings.Join(v, ", ")
		default:
			row[i] = fmt.Sprint(v)
		}
	}
	t.rows = append(t.rows, row)
}

func (t *table) text(out io.Writer) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, strings.ToUpper(strings.ReplaceAll(strings.Join(t.header, "\t"), "_", " ")))
	for _, row := range t.rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}
	return w.Flush()
}

func (t *table) csv(out io.Writer) error {
	w := csv.NewWriter(out)
	if err := w.Write(t.header); err != nil {
		return err
	}
	if err := w.WriteAll(t.rows); err != nil {
		return err
	}
	return w.Error()
}

// write emits value as JSON, rows as CSV, or calls text.
func write(out io.Writer, format string, value any, rows *table, text func() error) error {
	switch format {
	case "json":
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(value)
	case "csv":
		return rows.csv(out)
	}
	return text()
}

/** Report writes one report about script.
 *
 * Parameters:
 *   out (io.Writer) — where the report goes
 *   script (*Script) — from Analyze or LoadScript
 *   name (string) — scene, location, character, cast or statistics
 *   opts (ReportOptions) — format, character and ordering
 *
 * Returns:
 *   error — an unknown report or character (exit 1), or a failed write
 *
 * Example:
 *   err := Report(os.Stdout, script, "cast", ReportOptions{Format: "csv"})
 */
func Report(out io.Writer, script *Script, name string, opts ReportOptions) error {
	switch name {
	case "scene":
		return sceneReport(out, script, opts)
	case "location":
		return locationReport(out, script, opts)
	case "character":
		return characterReport(out, script, opts)
	case "cast":
		return castReport(out, script, opts)
	case "statistics":
		return statisticsReport(out, script, opts)
	}
	return fmt.Errorf("%w: unknown report %q", ErrUsage, name)
}

const estimateNote = "Page lengths are estimates."

func sceneReport(out io.Writer, script *Script, opts ReportOptions) error {
	rows := &table{header: []string{"number", "int_ext", "location", "time", "pages", "characters", "in_action_only"}}
	for _, s := range script.Scenes {
		rows.add(s.Number, s.IntExt, s.Location, s.Time, FormatEighths(s.Eighths), s.Speakers, s.Mentioned)
	}
	type scene struct {
		Scene
		Pages    string    `json:"pages"`
		Speeches []*Speech `json:"speeches,omitempty"` // left out here
	}
	value := []scene{}
	for _, s := range script.Scenes {
		value = append(value, scene{Scene: *s, Pages: FormatEighths(s.Eighths)})
	}
	return write(out, opts.Format, value, rows, func() error {
		if err := rows.text(out); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "\n%d scenes. %s\n", len(script.Scenes), estimateNote)
		return err
	})
}

type locationEntry struct {
	Location string   `json:"location"`
	Scenes   int      `json:"scenes"`
	Int      int      `json:"int"`
	Ext      int      `json:"ext"`
	Times    []string `json:"times"`
	Numbers  []string `json:"scene_numbers"`
}

func locations(script *Script, alpha bool) []*locationEntry {
	list := []*locationEntry{}
	byName := map[string]*locationEntry{}
	for _, s := range script.Scenes {
		l := byName[s.Location]
		if l == nil {
			l = &locationEntry{Location: s.Location}
			byName[s.Location] = l
			list = append(list, l)
		}
		l.Scenes++
		if strings.Contains(s.IntExt, "INT") {
			l.Int++
		}
		if strings.Contains(s.IntExt, "EXT") {
			l.Ext++
		}
		if s.Time != "" && !slices.Contains(l.Times, s.Time) {
			l.Times = append(l.Times, s.Time)
		}
		l.Numbers = append(l.Numbers, s.Number)
	}
	sort.SliceStable(list, func(i, j int) bool {
		if !alpha && list[i].Scenes != list[j].Scenes {
			return list[i].Scenes > list[j].Scenes
		}
		return alpha && list[i].Location < list[j].Location
	})
	return list
}

func locationReport(out io.Writer, script *Script, opts ReportOptions) error {
	list := locations(script, opts.Alpha)
	rows := &table{header: []string{"location", "scenes", "int", "ext", "times", "scene_numbers"}}
	for _, l := range list {
		rows.add(l.Location, l.Scenes, l.Int, l.Ext, l.Times, l.Numbers)
	}
	return write(out, opts.Format, list, rows, func() error { return rows.text(out) })
}

type castEntry struct {
	Name           string   `json:"name"`
	Scenes         int      `json:"scenes"`
	SpeakingScenes int      `json:"speaking_scenes"`
	Speeches       int      `json:"speeches"`
	Words          int      `json:"words"`
	First          string   `json:"first_scene"`
	Last           string   `json:"last_scene"`
	Locations      []string `json:"locations"`
}

func cast(script *Script) []*castEntry {
	list := []*castEntry{}
	for _, name := range script.Names {
		c := &castEntry{Name: name}
		for _, s := range script.Scenes {
			speaks := slices.Contains(s.Speakers, name)
			if !speaks && !slices.Contains(s.Mentioned, name) {
				continue
			}
			if c.Scenes == 0 {
				c.First = s.Number
			}
			c.Scenes++
			c.Last = s.Number
			if speaks {
				c.SpeakingScenes++
			}
			if !slices.Contains(c.Locations, s.Location) {
				c.Locations = append(c.Locations, s.Location)
			}
			for _, speech := range s.Speeches {
				if slices.Contains(speech.Characters, name) {
					c.Speeches++
					c.Words += speech.Words
				}
			}
		}
		list = append(list, c)
	}
	return list
}

func castReport(out io.Writer, script *Script, opts ReportOptions) error {
	list := cast(script)
	if opts.Alpha {
		sort.SliceStable(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	}
	rows := &table{header: []string{"name", "scenes", "speaking_scenes", "speeches", "words", "first_scene", "last_scene", "locations"}}
	for _, c := range list {
		rows.add(c.Name, c.Scenes, c.SpeakingScenes, c.Speeches, c.Words, c.First, c.Last, c.Locations)
	}
	return write(out, opts.Format, list, rows, func() error { return rows.text(out) })
}

type characterScene struct {
	Number    string    `json:"number"`
	Heading   string    `json:"heading"`
	Mentioned bool      `json:"in_action_only"`
	Speeches  []*Speech `json:"speeches"`
}

type characterDetail struct {
	*castEntry
	SpeaksWith []string          `json:"shares_scenes_with"`
	Detail     []*characterScene `json:"scene_detail"`
}

// findCharacter looks a name up, following aliases. The error for an unknown
// name lists the names that contain it.
func findCharacter(script *Script, name string) (*castEntry, error) {
	want := normalizeName(name)
	if alias, ok := script.aliases[want]; ok {
		want = alias
	}
	var near []string
	for _, c := range cast(script) {
		if c.Name == want {
			return c, nil
		}
		if want != "" && strings.Contains(c.Name, want) {
			near = append(near, c.Name)
		}
	}
	msg := fmt.Sprintf("no character %q speaks in this script", name)
	if len(near) > 0 {
		msg += ", did you mean " + strings.Join(near, ", ") + "?"
	}
	return nil, failure(ExitNotFound, "%s", msg)
}

func characterReport(out io.Writer, script *Script, opts ReportOptions) error {
	entry, err := findCharacter(script, opts.Character)
	if err != nil {
		return err
	}
	detail := &characterDetail{castEntry: entry, SpeaksWith: []string{}}
	rows := &table{header: []string{"scene", "heading", "parenthetical", "dialogue", "words"}}
	for _, s := range script.Scenes {
		speaks := slices.Contains(s.Speakers, entry.Name)
		if !speaks && !slices.Contains(s.Mentioned, entry.Name) {
			continue
		}
		cs := &characterScene{Number: s.Number, Heading: s.Heading, Mentioned: !speaks, Speeches: []*Speech{}}
		for _, speech := range s.Speeches {
			if slices.Contains(speech.Characters, entry.Name) {
				cs.Speeches = append(cs.Speeches, speech)
				rows.add(s.Number, s.Heading, strings.Join(speech.Parentheticals, " "), speech.Text, speech.Words)
			}
		}
		for _, other := range s.Characters() {
			if other != entry.Name && !slices.Contains(detail.SpeaksWith, other) {
				detail.SpeaksWith = append(detail.SpeaksWith, other)
			}
		}
		detail.Detail = append(detail.Detail, cs)
	}
	return write(out, opts.Format, detail, rows, func() error {
		share := 0
		if script.DialogueWords > 0 {
			share = (entry.Words*100 + script.DialogueWords/2) / script.DialogueWords
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%s\n\nScenes: %d (speaks in %d), first %s, last %s\n", entry.Name, entry.Scenes, entry.SpeakingScenes, entry.First, entry.Last)
		fmt.Fprintf(&b, "Speeches: %d\nWords: %d (%d%% of the dialogue)\n", entry.Speeches, entry.Words, share)
		fmt.Fprintf(&b, "Locations: %s\nShares scenes with: %s\n", strings.Join(entry.Locations, ", "), strings.Join(detail.SpeaksWith, ", "))
		for _, s := range detail.Detail {
			fmt.Fprintf(&b, "\nScene %s: %s\n", s.Number, s.Heading)
			if s.Mentioned {
				b.WriteString("  (named in the action, does not speak)\n")
			}
			for _, speech := range s.Speeches {
				b.WriteString("\n")
				for _, p := range speech.Parentheticals {
					fmt.Fprintf(&b, "    %s\n", p)
				}
				fmt.Fprintf(&b, "    %s\n", strings.ReplaceAll(speech.Text, "\n", "\n    "))
			}
		}
		_, err := io.WriteString(out, b.String())
		return err
	})
}

type statistic struct {
	Section string `json:"section"`
	Name    string `json:"name"`
	Value   string `json:"value"`
}

func statisticsReport(out io.Writer, script *Script, opts ReportOptions) error {
	stats := []statistic{}
	add := func(section, name string, value any) {
		stats = append(stats, statistic{section, name, fmt.Sprint(value)})
	}
	add("Words", "Total", script.Words)
	add("Words", "Dialogue", script.DialogueWords)
	add("Words", "Action", script.ActionWords)

	add("Pages", "Estimated", FormatEighths(Eighths(script.Lines)))

	types := make([]string, 0, len(script.Elements))
	for t := range script.Elements {
		types = append(types, t)
	}
	sort.Strings(types)
	for _, t := range types {
		add("Elements", t, script.Elements[t])
	}

	add("Scenes", "Total", len(script.Scenes))
	var longest *Scene
	sum := 0
	intExt, times := map[string]int{}, map[string]int{}
	for _, s := range script.Scenes {
		sum += s.Eighths
		if longest == nil || s.Eighths > longest.Eighths {
			longest = s
		}
		intExt[s.IntExt]++
		times[s.Time]++
	}
	counts := func(section string, m map[string]int) {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			name := k
			if name == "" {
				name = "(not given)"
			}
			add(section, name, m[k])
		}
	}
	if longest != nil {
		add("Scenes", "Average pages", FormatEighths((sum+len(script.Scenes)/2)/len(script.Scenes)))
		add("Scenes", "Longest", longest.Number+" "+longest.Heading+" ("+FormatEighths(longest.Eighths)+")")
		add("Scenes", "Locations", len(locations(script, false)))
	}
	counts("Interior or exterior", intExt)
	counts("Time of day", times)

	list := cast(script)
	add("Characters", "Speaking characters", len(list))
	speeches := 0
	for _, c := range list {
		speeches += c.Speeches
	}
	add("Characters", "Speeches", speeches)
	sort.SliceStable(list, func(i, j int) bool { return list[i].Words > list[j].Words })
	for i := 0; i < len(list) && i < 5; i++ {
		add("Most words", list[i].Name, strconv.Itoa(list[i].Words))
	}

	rows := &table{header: []string{"section", "name", "value"}}
	for _, s := range stats {
		rows.add(s.Section, s.Name, s.Value)
	}
	return write(out, opts.Format, stats, rows, func() error {
		section := ""
		w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, s := range stats {
			if s.Section != section {
				if section != "" {
					fmt.Fprintln(w)
				}
				section = s.Section
				fmt.Fprintln(w, section)
			}
			fmt.Fprintf(w, "  %s\t%s\n", s.Name, s.Value)
		}
		fmt.Fprintf(w, "\n%s\n", estimateNote)
		return w.Flush()
	})
}
