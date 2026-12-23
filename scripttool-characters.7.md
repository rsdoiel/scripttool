---
title: scripttool-characters
section: 7
header: user manual
footer: "scripttool 0.0.16"
author: R. S. Doiel
---

# NAME

scripttool-characters - list the characters in a Fountain file

# SYNOPSIS

scripttool characters [-alpha] [-alias FROM=TO] [INPUT_FILENAME]

# DESCRIPTION

Lists the speaking characters, one per line, in order of first appearance;
-alpha sorts them by name instead. The input format follows the file name,
as for the other reports; see the reports topic.

# EXAMPLES

~~~shell
    scripttool characters screenplay.fountain
    scripttool characters -alpha screenplay.fountain
~~~
