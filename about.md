---
title: scripttool
abstract: |-
  A library and command line program for working with fdx (Final Draft XML), osf, Fade In and Fountain formatted Screen Play files.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903


maintainer:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903

repository_code: https://github.com/rsdoiel/scripttool
version: 0.0.14
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - GitHub
  - text markup
  - screen play

date_released: 2026-11-28
---

About this software
===================

## scripttool 0.0.14

fdx2osf and fdx2fadein no longer write an empty document, and Fade In 5.0.15 opens the .fadein files scripttool writes (pull request #5); requires osf v0.0.10, fountain v1.0.4 and fdx v1.0.5. The command follows the workspace exit codes (2 usage, 65 data, 66 no input, 73 cannot create, 74 io, 77 no permission) instead of exiting 1 for every failure, and writes its output only after the conversion succeeds. The help text starts with YAML front matter, the documentation website is published for the Markdown web (index.md, /.well-known/toc.opml, a Markdown alternate link on each page), release.bash and release.ps1 resume an interrupted draft release, and the BSD source headers are replaced with the AGPL notice. Go 1.27.4 is the minimum version.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)




## Maintainers

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)


A library and command line program for working with fdx (Final Draft XML), osf, Fade In and Fountain formatted Screen Play files.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/scripttool)
  - [Issue Tracker](https://github.com/rsdoiel/scripttool/issues)

## Programming languages

- Go >= 1.27.4




## Software Requirements

- Go >= 1.27.4
- github.com/rsdoiel/fountain >= 1.0.4
- github.com/rsdoiel/fdx >= 1.0.5
- github.com/rsdoiel/osf >= 0.0.10


## Software Suggestions

- CMTools >= 0.0.45b
- Pandoc >= 3.9
- GNU Make >= 3


