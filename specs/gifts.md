# Gifts

A secret code opens something exclusive, which for now is always a theme. The program does not
have the gifts inside it, and neither the program nor this repository tells which ones exist.

## Rules

- A gift is data. Elo reads it, checks it, and draws it. It never runs anything from it.
- There is no server. The code is the key of an encrypted file that anybody may download, so
  guessing a code must stay impossible: it is always drawn by a computer, never chosen.
- Never write the content of a gift, a code, or who has it in this repository: not in issues,
  commits, tests, samples, or here.
- Each person has their own code, even for the same theme, so one can be cancelled alone.
- Whoever opened a gift keeps it, and could copy it. Cancelling a code only stops new uses.
- The art is original, as in every theme.

## The code

12 characters in three groups, such as `K7QX-9M2D-TR4H`, from `0123456789ABCDEFGHJKMNPQRSTVWXYZ`.
That is 2^60 codes. Letter case, spaces, and hyphens do not matter, and `O`, `I`, and `L` are read
as `0`, `1`, and `1`.

`internal/gift` turns the code into a secret with PBKDF2 (SHA-256, 600,000 rounds, salt
`elo gift 1`), which takes a fraction of a second, and then HKDF derives two independent values:

| Purpose | Size | Use |
| --- | --- | --- |
| `name` | 16 bytes | name of the file, in hexadecimal |
| `key` | 32 bytes | key of AES-256-GCM, with a random nonce at the start of the file |

GCM also refuses a file that somebody changed. Changing any of these values makes every code that
already exists stop working.

## Where everything is

| What | Where |
| --- | --- |
| Encrypted gifts | branch `gifts` of this repository, always with a single commit |
| Original themes, and who has each code | a private repository of the author |
| What a user opened | `~/.elo/gifts/<name>.toml`, no longer encrypted |

Elo downloads `https://github.com/3nderXP/elo/raw/gifts/<name>` once. `ELO_GITHUB` replaces the
address, for tests. Anybody can count the files of the branch, and nothing else.

## In the program

`elo unlock <code>`, and the `✦` button of the main menu, which also starts to use the theme. The
button is not in a page of the settings, because a code may open anything. The theme joins the list after the ones of the program. Typing the code again brings the
newest version of the gift. A code that does not exist, no internet, a damaged gift, and a gift
for a newer Elo have different messages. When the file of a theme is gone, Elo uses the default.

## Giving a gift

`cmd/elo-gift` is for the author of Elo, and is not part of the installed program. It needs Git,
already signed in to GitHub. Run it with `--folder <private repository>`:

```text
elo-gift preview <theme>        see a theme in the gallery
elo-gift new <theme> <person>   draw a code, publish the gift, and print the code
elo-gift list                   who has each code
elo-gift cancel <code>          take a gift away from the internet
elo-gift publish                send every gift again, after a theme changed
```

The private repository has the themes in `themes/<theme>.toml` and the codes in `gifts.toml`. Each
command that changes something saves the private repository first, and then replaces the branch
`gifts`. `new` refuses a theme that cannot be drawn or that is hard to read, and only ends when
the code opens the gift from the internet. For who already has a code for a theme, it prints the
same one.

## File of a theme

TOML with the same parts as `internal/tui/theme/theme.go`, which explains each one. There is a
complete example in `internal/tui/theme/testdata/desert.toml`.

| Part | Content |
| --- | --- |
| `format`, `kind` | `1` and `"theme"`. Another value asks for a newer Elo |
| `name` | what people see, with up to 32 bytes |
| `[palette]` | `text`, `muted`, `accent`, `structure`, `selection`, `alert`, `ink`, `panel`, `stone`, `stone-lit`, `stone-dark`, `wood`, `wood-lit`, `wood-dark` |
| `[sky]` | `top`, `bottom`, `motes = { color, drift = [x, y] }` |
| `[[sky.things]]` | what is behind the hills |
| `[[hills]]` | up to 6 lands, from the farthest |
| `[[things]]` | up to 40 pictures, from the farthest |
| `[ground]`, `[ceiling]` | lands. The ceiling is optional |

Colors are `"#RRGGBB"`. A **thing** has `art`, `colors = { letter = color }`, `position` (`standing`,
`hanging`, `floating`, `afloat`, `distant`), `spacing`, and maybe `room`, `distance`,
`stem = { rows, above, most }`, `finer`, and `smaller`. Art has up to 64 rows and columns.

- With `at` instead of `spacing`, a thing appears once, and `at` is the part of the width where its
  middle is. The main menu covers the center, so a character goes near `0.175`.
- `finer` is the same picture with twice the pixels, for a character. Terminals smaller than about
  144×42 show `art`, which may be simpler.

A **land** has `shape`, `surface`, `soil`, `cover`, and maybe `glow` and `liquid = { color, level }`.
Its shape is a list, and what is in it is added together:

| `kind` | Numbers, in blocks |
| --- | --- |
| `hills` | `middle`, `waves = [[height, length, start]]` |
| `plateaus` | `pieces = [[width, height]]` |
| `dunes` | `height`, `length` |
| `domes` | `every`, `width`, `height` |
| `spikes` | `every`, `height` |
| `islands` | `every`, `width`, `lowest`, `highest`, `depth`. Always alone |

An unknown part, a number out of its limits, and art with holes or letters without a color are
refused.
