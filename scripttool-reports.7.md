---
title: scripttool-reports
section: 7
header: user manual
footer: "scripttool 0.0.16"
author: R. S. Doiel
---

# NAME

scripttool-reports - report on a screenplay

# SYNOPSIS

scripttool scene [OPTIONS] [INPUT_FILENAME]

scripttool location [OPTIONS] [INPUT_FILENAME]

scripttool character [OPTIONS] NAME [INPUT_FILENAME]

scripttool cast [OPTIONS] [INPUT_FILENAME]

scripttool statistics [OPTIONS] [INPUT_FILENAME]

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
    scripttool scene screenplay.fountain
    scripttool location -csv screenplay.fdx locations.csv
    scripttool character "Mrs. Voss" screenplay.fadein
    scripttool cast -alias "TEX'S VOICE=TEX" screenplay.osf
~~~
