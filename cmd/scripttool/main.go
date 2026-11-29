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

// scripttool is a tool for working with screenplay file formats.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path"

	// My packages
	"github.com/rsdoiel/scripttool"
)

func main() {
	appName := path.Base(os.Args[0])
	var showHelp, showLicense, showVersion bool

	// Only the options before the verb belong to main; the verb parses its own.
	fset := flag.NewFlagSet(appName, flag.ContinueOnError)
	fset.SetOutput(io.Discard)
	fset.BoolVar(&showHelp, "h", false, "display help")
	fset.BoolVar(&showHelp, "help", false, "display help")
	fset.BoolVar(&showLicense, "l", false, "display license")
	fset.BoolVar(&showLicense, "license", false, "display license")
	fset.BoolVar(&showVersion, "v", false, "display version")
	fset.BoolVar(&showVersion, "version", false, "display version")
	if err := fset.Parse(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v, run '%s -help'\n", appName, err, appName)
		os.Exit(scripttool.ExitUsage)
	}
	if showHelp {
		fmt.Println(scripttool.FmtCliText(scripttool.HelpText, appName, "", scripttool.Version))
		os.Exit(0)
	}
	if showLicense {
		fmt.Println(scripttool.FmtCliText(scripttool.LicenseText, appName, "", scripttool.Version))
		os.Exit(0)
	}
	if showVersion {
		fmt.Printf("%s %s\n", appName, scripttool.Version)
		os.Exit(0)
	}

	// The verb and everything after it, as RunScripttool takes them.
	args := append([]string{os.Args[0]}, fset.Args()...)
	if err := scripttool.RunScripttool(os.Stdin, os.Stdout, os.Stderr, args); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %s\n", appName, err)
		os.Exit(scripttool.ExitCode(err))
	}
}
