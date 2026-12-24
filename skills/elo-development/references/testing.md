# Elo testing

Create temporary `ELO_HOME` and `.minecraft` roots. Never access real user
data. Cover original, absent, replaced, external, broken, and divergent paths;
instance switching; reset; spaces in paths; and backup-preserving failures.

Go tests sit next to the code. The shell suites test the executable from the outside.
Commands and what each suite covers: `specs/testing.md`.

Keep tests deterministic, offline, and dependency-free.
