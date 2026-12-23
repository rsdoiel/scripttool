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

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

const reportScript = `Title: Probe

FADE IN:

INT. APARTMENT - KITCHEN - DAY #1#

REGGIE cooks. Peter watches. A man passes.

REGGIE
(cheerful)
Sit down, please.

PETER (O.S.)
No.

[[a private note]]

EXT. PARK -- NIGHT #2A#

MRS. VOSS AND OLD MAN
We are here.

REGGIE'S VOICE (V.O.)
Hello.

EXT. PARK - DAY

Nothing moves.

THE END
`

func analyzed(t *testing.T, src string, aliases map[string]string) *Script {
	t.Helper()
	s, err := Analyze([]byte(src), aliases)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAnalyzeScenes(t *testing.T) {
	s := analyzed(t, reportScript, nil)
	var got [][]string
	for _, sc := range s.Scenes {
		got = append(got, []string{sc.Number, sc.IntExt, sc.Location, sc.Time, strings.Join(sc.Speakers, ";"), strings.Join(sc.Mentioned, ";")})
	}
	want := [][]string{
		{"1", "INT", "APARTMENT - KITCHEN", "DAY", "REGGIE;PETER", ""},
		{"2A", "EXT", "PARK", "NIGHT", "MRS. VOSS;OLD MAN;REGGIE'S VOICE", ""},
		// The script has numbers, so an unnumbered scene gets none.
		{"-", "EXT", "PARK", "DAY", "", ""},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}

func TestAnalyzeRunningCountWithoutNumbers(t *testing.T) {
	s := analyzed(t, "INT. A - DAY\n\nX.\n\nEXT. B\n\nY.\n", nil)
	if len(s.Scenes) != 2 || s.Scenes[0].Number != "1" || s.Scenes[1].Number != "2" || s.Scenes[1].Location != "B" || s.Scenes[1].Time != "" {
		t.Errorf("got %+v %+v", s.Scenes[0], s.Scenes[1])
	}
}

func TestAnalyzeMentionsAndAliases(t *testing.T) {
	src := "INT. A - DAY\n\nREGGIE\nHi.\n\nPETER\nHi.\n\nINT. B - DAY\n\nPeter waits for REGGIE.\n\nMRS. LAMPERT\nYes.\n"
	s := analyzed(t, src, map[string]string{"mrs. lampert": "Reggie"})
	got := s.Scenes[1]
	if strings.Join(got.Speakers, ";") != "REGGIE" || strings.Join(got.Mentioned, ";") != "PETER" {
		t.Errorf("speakers %q, mentioned %q", got.Speakers, got.Mentioned)
	}
}

func TestEighths(t *testing.T) {
	for lines, want := range map[int]string{0: "0", 1: "1/8", 7: "2/8", 55: "1", 56: "1 1/8", 110: "2"} {
		if got := FormatEighths(Eighths(lines)); got != want {
			t.Errorf("%d lines: got %q, want %q", lines, got, want)
		}
	}
	// Dialogue wraps at 35 characters: heading 1+1, speech 1+2+1.
	s := analyzed(t, "INT. A - DAY\n\nBOB\n"+strings.Repeat("word ", 12)+"\n", nil)
	if s.Scenes[0].Lines != 6 {
		t.Errorf("lines %d, want 6", s.Scenes[0].Lines)
	}
}

func runReport(t *testing.T, name string, opts ReportOptions) string {
	t.Helper()
	var out bytes.Buffer
	if err := Report(&out, analyzed(t, reportScript, nil), name, opts); err != nil {
		t.Fatalf("%s %+v: %s", name, opts, err)
	}
	return out.String()
}

// Every report writes text, JSON that parses and CSV with a header row.
func TestReportFormats(t *testing.T) {
	for _, name := range []string{"scene", "location", "character", "cast", "statistics"} {
		opts := ReportOptions{Character: "Reggie"}
		text := runReport(t, name, opts)
		if !strings.Contains(text, "PARK") && name != "character" && name != "statistics" {
			t.Errorf("%s text: %s", name, text)
		}
		opts.Format = "json"
		var v any
		if err := json.Unmarshal([]byte(runReport(t, name, opts)), &v); err != nil {
			t.Errorf("%s json: %s", name, err)
		}
		opts.Format = "csv"
		rows, err := csv.NewReader(strings.NewReader(runReport(t, name, opts))).ReadAll()
		if err != nil || len(rows) < 2 {
			t.Errorf("%s csv: %d rows, %v", name, len(rows), err)
		}
	}
}

func TestReportContents(t *testing.T) {
	for name, want := range map[string][]string{
		"scene":      {"2A", "APARTMENT - KITCHEN", "NIGHT", "MRS. VOSS", "1/8", "estimate"},
		"location":   {"PARK", "2A, -"},
		"character":  {"REGGIE", "(cheerful)", "Sit down, please.", "PETER"},
		"cast":       {"OLD MAN", "REGGIE'S VOICE"},
		"statistics": {"Scenes", "Speaking characters", "Words"},
	} {
		got := runReport(t, name, ReportOptions{Character: "REGGIE"})
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in:\n%s", name, w, got)
			}
		}
	}
	var out bytes.Buffer
	if err := Report(&out, analyzed(t, reportScript, nil), "character", ReportOptions{Character: "REG"}); err == nil || !strings.Contains(err.Error(), "REGGIE") {
		t.Errorf("unknown character should fail and suggest a name, got %v", err)
	}
}

// Multi word names were dropped from the character list.
func TestCharacterListKeepsMultiWordNames(t *testing.T) {
	var out bytes.Buffer
	src := "INT. A - DAY\n\nMRS. VOSS\nHello.\n\nOLD MAN\nHi.\n\nTEX AND GIDEON\nYes.\n\nBOB (V.O.)\nNo.\n\nHAM, JR.\nNo.\n"
	if err := CharacterList(strings.NewReader(src), &out, false); err != nil {
		t.Fatal(err)
	}
	if want := "MRS. VOSS\nOLD MAN\nTEX\nGIDEON\nBOB\nHAM, JR.\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// The same sample in each format gives the same scenes and speakers.
func TestLoadEveryFormat(t *testing.T) {
	for _, sample := range []string{"sample-01", "sample-02"} {
		var want []string
		for _, ext := range []string{".fountain", ".fdx", ".osf", ".fadein"} {
			s, err := LoadScript("testdata/"+sample+ext, nil, nil)
			if err != nil {
				if ext == ".osf" {
					continue
				}
				t.Fatalf("%s%s: %s", sample, ext, err)
			}
			var got []string
			for _, sc := range s.Scenes {
				got = append(got, sc.Location+"|"+sc.Time+"|"+strings.Join(sc.Speakers, ";"))
			}
			if want == nil {
				want = got
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s%s:\n got %q\nwant %q", sample, ext, got, want)
			}
		}
	}
}

// FADE IN: does not start a scene, and counts the same however it is typed.
func TestFadeInCountsTheSameForcedOrNot(t *testing.T) {
	plain := analyzed(t, "FADE IN:\n\nINT. A - DAY\n\nX.\n", nil)
	forced := analyzed(t, "!FADE IN:\n\nINT. A - DAY\n\nX.\n", nil)
	if plain.Words != forced.Words || plain.Lines != forced.Lines || len(plain.Scenes) != 1 {
		t.Errorf("plain %d words %d lines, forced %d words %d lines", plain.Words, plain.Lines, forced.Words, forced.Lines)
	}
}
