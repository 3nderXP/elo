# Language and localization

## Source language

English is the language of the repository: code, comments, tests, specs, skills,
README, release notes, commits, and pull requests. Portuguese is allowed only in
translation catalogs: `internal/i18n/brazilian_portuguese.go`,
`site/assets/i18n/`, and `site/assets/js/terminal-text.js`; and in `site/pt-br/`, which
`scripts/gen-translations.py` writes from them.

## Program languages

Elo supports English (`en`) and Brazilian Portuguese (`pt-BR`).

`ELO_LANG` decides the language, then the one saved in the settings, and then the first
variable with a value: `LC_ALL`, `LC_MESSAGES`, `LANG`. Without any, the system answers,
such as on Windows, which sets none of them. A choice in the settings is
visible at once, even where `ELO_LANG` is set. Any Portuguese locale selects `pt-BR`. An unsupported
language selects English. Scripts that read Elo's output should set
`ELO_LANG=en`.

## Rules for code

- Every text shown to the user lives in `internal/i18n`. `cmd/elo` picks the
  language and passes the messages in. No other package checks the language.
- The core never returns text for the user. It returns data and typed errors,
  and the interface chooses the message.
- A message with values is a function that returns the whole sentence. Do not join
  translated pieces: word order and plurals change between languages.
- A new message is added to every catalog in the same pull request. A test fails
  when one is missing.
- Write natural Brazilian Portuguese, not a literal translation.
- Write as a person would say it, in short sentences and with the words of players. Say
  what the user gets, not how Elo does it. Avoid terms such as "orphan" or "adopt" on
  the screen.
- An action has the name of its result, and a purpose or a tip says the rest. Each section of
  the menu says what is inside it.
- Check that screens fit the longer language, and measure text by its displayed
  width, not by bytes.

A new language is one catalog file plus its entries in `languagesByCode` and
`catalogs`.

## Words of the interface

One word for each idea, on every screen, in the commands, and on the website.

| Idea | English | Portuguese | Not |
| --- | --- | --- | --- |
| Minecraft uses the instance | activate, active | ativar, ativa | link, relink |
| Activate, and open the launcher | play | jogar | launch, start |
| The user takes something out, and can undo it | remove | remover | |
| Something is gone forever | delete | apagar | remove |
| An addon stays, and the game does not open it | turn off, off | desligar, desligado | disable, inactive |
| The game opens it again | turn on | ligar | enable, activate |
| A file that Elo installed or takes care of | installed | instalado | managed |
| A file that the user put there | by hand | manual | external |
| A file that is not what Elo installed | changed | alterado | modified |
| An addon that updates leave alone | locked | travado | pinned |
| A mod or folder that is not there | missing | faltando | absent |
| The original files of the user | your files | seus arquivos | original directories |

Commands, options, and stored values keep their own names, such as `elo addons pin`.

## What never changes with the language

Command and flag names, configuration keys, stored values, paths, exit codes,
and safety behavior.
