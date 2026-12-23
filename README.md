
[![Project Status: Active – The project has reached a stable, usable state and is being actively developed.](https://www.repostatus.org/badges/latest/active.svg)](https://www.repostatus.org/#active)

# scripttool

A tool for working with screenplay file formats (e.g. fdx, fountain, osf, FadeIn).

Converting to fountain format
-----------------------------

Convert from *screenplay.fdx* to *screenplay.fountain*

~~~shell
    scripttool fdx2fountain screenplay.fdx screenplay.fountain
~~~

Convert from *screenplay.fadein* to *screenplay.fountain*

~~~shell
    scripttool fadein2fountain screenplay.fadein screenplay.fountain
~~~

Convert from *screenplay.osf* to *screenplay.fountain*

~~~shell
    scripttool osf2fountain screenplay.osf screenplay.fountain
~~~


Working with fountain files
---------------------------

Pretty print fountain files

~~~shell
    scripttool fountainfmt screenplay.fountain
~~~

Render a fountain file as JSON

~~~shell
    scripttool fountain2json screenplay.fountain
~~~


Convert from fountain format
----------------------------

Convert from *screenplay.fountain* to *screenplay.fdx*

~~~shell
    scripttool fountain2fdx screenplay.fountain screenplay.fdx
~~~

Convert from *screenplay.fountain* to *screenplay.fadein*

~~~shell
    scripttool fountain2fadein screenplay.fountain screenplay.fadein
~~~

Convert from *screenplay.fountain* to *screenplay.osf*

~~~shell
    scripttool fountain2osf screenplay.fountain screenplay.osf
~~~



Script Reports
--------------

Reports read Fountain, Final Draft (`.fdx`), OSF and Fade In files, picked by the file's extension. They write text, or CSV with `-csv` and JSON with `-json`.

Each scene's number, location, time of day, length and characters

~~~shell
    scripttool scene screenplay.fountain
~~~

How often each location appears in scene headings

~~~shell
    scripttool location -csv screenplay.fdx locations.csv
~~~

One character's scenes and dialogue

~~~shell
    scripttool character "Mrs. Voss" screenplay.fadein
~~~

Every speaking character with scenes, speeches, words and locations, treating two names as one

~~~shell
    scripttool cast -alias "TEX'S VOICE=TEX" screenplay.osf
~~~

Word, element, scene and character counts

~~~shell
    scripttool statistics screenplay.fountain
~~~

The speaking characters, one per line

~~~shell
    scripttool characters screenplay.fountain
~~~

Page lengths are estimates in eighths of a page. See [the reports topic](scripttool-reports.7.md) for how they are worked out.


Help
----

`scripttool help` prints the manual. `scripttool help index` lists the help topics and `scripttool help TOPIC` prints one, for example `scripttool help fdx`. Each topic also has a man page, `scripttool-TOPIC.7.md`.

Install
-------

Get a release from [GitHub](https://github.com/rsdoiel/scripttool/releases), or see [INSTALL.md](INSTALL.md), which also covers installing from source.

Build and test
--------------

You need Go 1.27.5 or later. Pandoc and GNU Make are only needed for the man page and the website, and `cmt` (CMTools) only to regenerate `version.go`, `about.md` and `CITATION.cff` from `codemeta.json`.

~~~shell
make          # build scripttool into bin/ and the man page into man/
make test     # go test ./...
make check    # gofmt -l and go vet; rewrites nothing
~~~
