# Language and localization

## Source language

English is the language of the repository: code, comments, tests, specs, skills,
README, release notes, commits, and pull requests. Portuguese is allowed only in
translation catalogs: `internal/i18n/brazilian_portuguese.go` and
`site/assets/i18n/`.

## Program languages

The Go program supports English (`en`) and Brazilian Portuguese (`pt-BR`). The
frozen Bash version stays in English.

The first variable with a value decides the language: `ELO_LANG`, `LC_ALL`,
`LC_MESSAGES`, `LANG`. Any Portuguese locale selects `pt-BR`. An unsupported
language selects English. Scripts that read Elo's output should set
`ELO_LANG=en`.

## Rules for code

- Every text shown to the user lives in `internal/i18n`. `cmd/elo` picks the
  language once and passes the messages in. No other package checks the language.
- The core never returns text for the user. It returns data and typed errors,
  and the interface chooses the message.
- A message with values is a function that returns the whole sentence. Do not join
  translated pieces: word order and plurals change between languages.
- A new message is added to every catalog in the same pull request. A test fails
  when one is missing.
- Write natural Brazilian Portuguese, not a literal translation.
- Check that screens fit the longer language, and measure text by its displayed
  width, not by bytes.

A new language is one catalog file plus its entries in `languagesByCode` and
`catalogs`.

## What never changes with the language

Command and flag names, configuration keys, stored values, paths, exit codes,
and safety behavior.
