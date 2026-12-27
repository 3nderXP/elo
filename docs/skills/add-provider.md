# Adding a provider

Read before proposing or writing a new catalog of addons or modpacks. What a provider is, the ones that
exist, and the ones that were rejected are in [providers](../specs/providers.md).

Open an issue before the code, and answer:

1. Do its terms allow other programs, and does it have an API that is documented or promised?
2. Does every file have an HTTPS address and a SHA-512? Elo refuses anything weaker.
3. Does it work without an account? Elo cannot keep keys yet.
4. What does it have that the others do not?

Then:

1. Create `internal/<name>`, with a client that implements `addon.Provider`. `About` tells the
   types that it has. Use `internal/web` for the requests, and `web.Printable` for every text,
   because anyone can choose the name of a project.
2. A provider of modpacks without archives also implements `modpack.Lister`. `Trusts` accepts
   only its own hosts.
3. Connect it in `cmd/elo/main.go`, with a variable such as `ELO_FTB_API` for tests.
4. Test it with a local server, as `internal/ftb` and `tests/test_ftb.sh` do. No test uses the
   internet.
5. Update [providers](../specs/providers.md), the README, [limitations](../specs/limitations.md), and the site.
