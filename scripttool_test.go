// Copyright (C) 2021-2026 R. S. Doiel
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

// scripttool is a package focused on converting to/from different
// file formats used in working with scripts, screenplays and other
// creative writing.
//
// @author R. S. Doiel, <rsdoiel@gmail.com>
package scripttool

import (
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"os"
	"path"
	"testing"

	// My Packages
	"github.com/rsdoiel/fdx"
)

var (
	expectedDocs map[string][]byte
)

func screenplayFile(t *testing.T, dir, fname string) {
	dName := "testout"
	if _, err := os.Stat(dName); os.IsNotExist(err) {
		os.MkdirAll(dName, 0775)
	}
	src, err := ioutil.ReadFile(path.Join(dir, fname))
	if err != nil {
		if fname == "Big-Fish.fdx" {
			fmt.Fprintf(os.Stderr, "Skipping %s\n", fname)
		} else {
			fmt.Fprintf(os.Stderr, "Skipping %s, %s\n", fname, err)
		}
		return
	}
	screenplay := new(fdx.FinalDraft)
	if err := xml.Unmarshal(src, &screenplay); err != nil {
		t.Errorf("%s", err)
		t.FailNow()
	} else {
		os.RemoveAll(path.Join("testout", path.Base(fname)))
		if src2, err := xml.MarshalIndent(screenplay, " ", "    "); err != nil {
			t.Errorf("%s", err)
		} else {
			if err := ioutil.WriteFile(path.Join("testout", path.Base(fname)), src2, 0666); err != nil {
				t.Errorf("%s", err)
			}
		}
	}
}

func TestConversion(t *testing.T) {
	screenplayFile(t, "testdata", "testplay-01a.fdx")
	screenplayFile(t, "testdata", "testplay-01b.fdx")
	screenplayFile(t, "testdata", "Big-Fish.fdx")
}

func TestMain(m *testing.M) {
	// Setup everything, process flags, etc.
	os.Exit(m.Run())
}
