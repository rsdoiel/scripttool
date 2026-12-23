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
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"slices"
	"strings"

	// My packages
	"github.com/rsdoiel/fdx"
	"github.com/rsdoiel/fountain"
	"github.com/rsdoiel/osf"

	// 3rdParty Packages
	"gopkg.in/yaml.v3"
)

/** writeFadeIn writes OSF XML as a FadeIn file: a zip archive holding one
 * entry, document.xml, which is the only name FadeIn (and FadeInTo*) read.
 *
 * Parameters:
 *   outputFName (string) — the .fadein file to create
 *   src ([]byte) — the OSF document, e.g. from OpenScreenplay.ToXML()
 *
 * Returns:
 *   error — from building the archive or writing the file
 *
 * Example:
 *   err := writeFadeIn("screenplay.fadein", src)
 */
func writeFadeIn(outputFName string, src []byte) error {
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	f, err := w.Create("document.xml")
	if err != nil {
		return err
	}
	if _, err := f.Write(src); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return ioutil.WriteFile(outputFName, buf.Bytes(), 0664)
}

/** fdxToOSF parses Final Draft XML and returns it as an OSF document, by way
 * of Fountain as the other conversions do.
 *
 * Parameters:
 *   in (io.Reader) — the .fdx source
 *
 * Returns:
 *   *osf.OpenScreenplay — the converted document
 *   error — from reading or parsing
 *
 * Example:
 *   doc, err := fdxToOSF(strings.NewReader(fdxSrc))
 */
func fdxToOSF(in io.Reader) (*osf.OpenScreenplay, error) {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return nil, err
	}
	document, err := fdx.Parse(src)
	if err != nil {
		return nil, err
	}
	screenplay, err := fountain.Parse([]byte(document.String()))
	if err != nil {
		return nil, err
	}
	return fountainToOSF(screenplay), nil
}

// FdxToFadeIn converts an input buffer from .fdx to FadeIn file
func FdxToFadeIn(in io.Reader, outputFName string) error {
	osfDoc, err := fdxToOSF(in)
	if err != nil {
		return err
	}
	src, err := osfDoc.ToXML()
	if err != nil {
		return err
	}
	return writeFadeIn(outputFName, src)
}

// FdxToFountain converts an input buffer from .fdx to a .fountain format.
func FdxToFountain(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}

	document, err := fdx.Parse(src)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", document.String())
	return nil
}

// FdxToJSON converts an input buffer from a .fdx file to a .json format
func FdxToJSON(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := fdx.Parse(src)
	if err != nil {
		return err
	}
	src, err = json.Marshal(document)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// FdxToYAML converts an input buffer from a .fdx file to a .yaml format
func FdxToYAML(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := fdx.Parse(src)
	if err != nil {
		return err
	}
	encoder := yaml.NewEncoder(out)
	encoder.SetIndent(2)
	err = encoder.Encode(document)
	if err != nil {
		return err
	}
	return nil
}

// FdxToOSF concerts an input buffer from .fdx to Open Screenplay Format 2.0
func FdxToOSF(in io.Reader, out io.Writer) error {
	osfDoc, err := fdxToOSF(in)
	if err != nil {
		return err
	}
	src, err := osfDoc.ToXML()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// OSFToFadeIn converts the input buffer from .osf to FadeIn file
func OSFToFadeIn(in io.Reader, outputFName string) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	src, err = document.ToXML()
	if err != nil {
		return err
	}
	return writeFadeIn(outputFName, src)
}

// OSFToFdx converts the input buffer from .osf to .fdx format.
func OSFToFdx(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	// Now convert to Fountain format
	screenplay, err := fountain.Parse([]byte(document.String()))
	if err != nil {
		return err
	}
	fdxDoc := fdx.NewFinalDraft()
	fdxDoc.FromFountain(screenplay)
	src, err = fdxDoc.ToXML()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// OSFToFountain converts the input buffer from .osf to .fountain format.
func OSFToFountain(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", document.String())
	return nil
}

// OSFToJSON converts the input buffer from .osf to .json format.
func OSFToJSON(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	src, err = json.Marshal(document)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// OSFToYAML converts the input buffer from .osf to .yaml format.
func OSFToYAML(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	encoder := yaml.NewEncoder(out)
	encoder.SetIndent(2)
	err = encoder.Encode(document)
	if err != nil {
		return err
	}
	return nil
}

// Fountain2Fountain reads a input buffer as .fountain and pretty prints output as .fountain
func FountainToFountain(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", document.String())
	return nil
}

// Fountain2Fdx converts an input buffer in .fountain format to output buffer in .fdx
func FountainToFdx(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	newDoc := fountainToFdx(document)
	src, err = newDoc.ToXML()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// FountainToOSF converts an input buffer in .fountain format to output buffer in .osf
func FountainToOSF(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	newDoc := fountainToOSF(document)
	src, err = newDoc.ToXML()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// FadeInToFDX converts an input file to .fdx format
func FadeInToFDX(inputFName string, out io.Writer) error {
	// NOTE: Need to unzip, extract document.xml then pass the source
	// of document.xml to osf.Parse()
	r, err := zip.OpenReader(inputFName)
	if err != nil {
		return err
	}
	defer r.Close()
	src := []byte{}
	for _, f := range r.File {
		if f.Name == "document.xml" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			src, err = ioutil.ReadAll(rc)
			if err != nil {
				return err
			}
			rc.Close()
			break
		}
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	// Convert OSF to Fountain
	screenplay, err := fountain.Parse([]byte(document.String()))
	if err != nil {
		return err
	}
	// Now convert the fountain format to .fdx
	fdxDoc := fdx.NewFinalDraft()
	fdxDoc.FromFountain(screenplay)
	src, err = fdxDoc.ToXML()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// FadeInToFountain converts an input file to .fountain format.
func FadeInToFountain(inputFName string, out io.Writer) error {
	// NOTE: Need to unzip, extract document.xml then pass the source
	// of document.xml to osf.Parse()
	r, err := zip.OpenReader(inputFName)
	if err != nil {
		return err
	}
	defer r.Close()
	src := []byte{}
	for _, f := range r.File {
		if f.Name == "document.xml" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			src, err = ioutil.ReadAll(rc)
			if err != nil {
				return err
			}
			rc.Close()
			break
		}
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", document.String())
	return nil
}

// FadeInToJSON converts an input file to JSON format.
func FadeInToJSON(inputFName string, out io.Writer) error {
	// NOTE: Need to unzip, extract document.xml then pass the source
	// of document.xml to osf.Parse()
	r, err := zip.OpenReader(inputFName)
	if err != nil {
		return err
	}
	defer r.Close()
	src := []byte{}
	for _, f := range r.File {
		if f.Name == "document.xml" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			src, err = ioutil.ReadAll(rc)
			if err != nil {
				return err
			}
			rc.Close()
			break
		}
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	src, err = json.Marshal(document)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// FadeInToYAML converts an input file to YAML format.
func FadeInToYAML(inputFName string, out io.Writer) error {
	// NOTE: Need to unzip, extract document.xml then pass the source
	// of document.xml to osf.Parse()
	r, err := zip.OpenReader(inputFName)
	if err != nil {
		return err
	}
	defer r.Close()
	src := []byte{}
	for _, f := range r.File {
		if f.Name == "document.xml" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			src, err = ioutil.ReadAll(rc)
			if err != nil {
				return err
			}
			rc.Close()
			break
		}
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	encoder := yaml.NewEncoder(out)
	encoder.SetIndent(2)
	err = encoder.Encode(document)
	if err != nil {
		return err
	}
	return nil
}

// FadeInToOSF converts an input file to .fountain format.
func FadeInToOSF(inputFName string, out io.Writer) error {
	// NOTE: Need to unzip, extract document.xml then pass the source
	// of document.xml to osf.Parse()
	r, err := zip.OpenReader(inputFName)
	if err != nil {
		return err
	}
	defer r.Close()
	src := []byte{}
	for _, f := range r.File {
		if f.Name == "document.xml" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			src, err = ioutil.ReadAll(rc)
			if err != nil {
				return err
			}
			rc.Close()
			break
		}
	}
	document, err := osf.Parse(src)
	if err != nil {
		return err
	}
	src, err = document.ToXML()
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s", src)
	return nil
}

// FountainToFadeIn converts an input buffer in .fountain format to output buffer in .fadein
func FountainToFadeIn(in io.Reader, outFName string) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	document, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	newDoc := fountainToOSF(document)
	src, err = newDoc.ToXML()
	if err != nil {
		return err
	}
	return writeFadeIn(outFName, src)
}

/** CharacterList writes the speaking characters of a Fountain document, one
 * per line, in order of first appearance.
 *
 * Parameters:
 *   in (io.Reader) — the Fountain document
 *   out (io.Writer) — where the list goes
 *   alphaSort (bool) — sort by name instead
 *
 * Returns:
 *   error — from reading or parsing
 *
 * Example:
 *   err := CharacterList(os.Stdin, os.Stdout, false)
 */
func CharacterList(in io.Reader, out io.Writer, alphaSort bool) error {
	src, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	script, err := Analyze(src, nil)
	if err != nil {
		return err
	}
	return writeNames(out, script, alphaSort)
}

func writeNames(out io.Writer, script *Script, alphaSort bool) error {
	names := slices.Clone(script.Names)
	if alphaSort {
		slices.Sort(names)
	}
	_, err := fmt.Fprintf(out, "%s\n", strings.Join(names, "\n"))
	return err
}

// FountainToHTML takes a fountain script and formats it in
// the fountain scrippets HTML markup that can be used
// with the scrippets CSS, see https://fountain.io/scrippets
// and https://johnaugust.com/2004/screenbox.
// FIXME: Write wrapping functioHTMLon and add appropriate writer
// method to fountain package.
func FountainToHTML(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	src, err = fountain.Run(src)
	if err != nil {
		return err
	}
	_, err = out.Write(src)
	return err
}

// FountainFmt pretty prints a fountain document, optionally
// passing on sections, synopsis and notes.
func FountainFmt(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	screenplay, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	_, err = out.Write([]byte(screenplay.String()))
	return err
}

// FountainToJSON convert .fountain file to JSON
func FountainToJSON(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	screenplay, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	src, err = screenplay.ToJSON()
	if err != nil {
		return err
	}
	_, err = out.Write(src)
	return err
}

// FountainToYAML convert .fountain file to YAML
func FountainToYAML(in io.Reader, out io.Writer) error {
	src, err := ioutil.ReadAll(in)
	if err != nil {
		return err
	}
	screenplay, err := fountain.Parse(src)
	if err != nil {
		return err
	}
	encoder := yaml.NewEncoder(out)
	encoder.SetIndent(2)
	return encoder.Encode(screenplay)
}
