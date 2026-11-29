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
// file formats used in working with scripts,screenplays and other
// creative writing.
//
// @author R. S. Doiel, <rsdoiel@gmail.com>
package scripttool

import (

	// My packages
	"github.com/rsdoiel/fdx"
	"github.com/rsdoiel/fountain"
	"github.com/rsdoiel/osf"
)

//
// Below are conversions to other formats (e.g. .osf/.fadein, and .fdx)
//

// fountainToOSF takes a Fountain struct and returns a osf.OpenScreenplay struct.
// NewOpenScreenplay20 sets type="Open Screenplay Format document" and
// version="20": FadeIn refuses a document whose type is empty.
func fountainToOSF(document *fountain.Fountain) *osf.OpenScreenplay {
	screenplay := osf.NewOpenScreenplay20()
	screenplay.FromFountain(document)
	return screenplay
}

// fountainToFdx takes a Fountain struct and returns a fdx.FinalDraft struct
func fountainToFdx(document *fountain.Fountain) *fdx.FinalDraft {
	screenplay := new(fdx.FinalDraft)
	screenplay.FromFountain(document)
	return screenplay
}
