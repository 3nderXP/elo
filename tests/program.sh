# Sourced by the suites: ELO is the program that they test, built when none is given.

ELO="${ELO_TEST_EXECUTABLE:-}"
if [[ -z "$ELO" ]]; then
  ELO="$TEST_ROOT/elo"
  (cd -- "$PROJECT_DIR" && go build -o "$ELO" ./cmd/elo)
fi
