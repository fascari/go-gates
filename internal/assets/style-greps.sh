#!/usr/bin/env bash
# Deterministic style checks for Go files. Costs no model tokens.
#
# Usage: style-greps.sh [--root DIR] [--waive CODES] [FILE...]
#   With no FILE, checks the Go files changed against HEAD (staged, unstaged and
#   untracked). Outside a git repo it checks every .go file under --root.
#   Generated files (mocks/, *.pb.go, *.gen.go, "Code generated" header) are skipped.
#   --waive CODES  comma-separated codes (S7,S11) the project recorded as its own
#                  convention. Their findings are reported as WARN, marked waived.
#   --added REF    report only lines added since the merge base with REF, plus
#                  every line of untracked files. Use it to review a pull request.
#   S7 is HARD only when the project generates its mocks.
#   The rules that need types (S15, S17, S18) run in go-gates as analyzers.
#
# Output: one line per finding, "HARD|WARN  CODE  file:line  message".
# Exit:   0 when no HARD finding, 1 when at least one HARD finding.
#         WARN lines are advisory and never fail the run.
#
# Compatible with bash 3.2 (macOS default).

set -u

ROOT="."
WAIVE=""
ADDED_REF=""
FILES=()
while [ $# -gt 0 ]; do
  case "$1" in
    --root) ROOT="$2"; shift 2 ;;
    --waive) WAIVE="$2"; shift 2 ;;
    --added) ADDED_REF="$2"; shift 2 ;;
    *) FILES+=("$1"); shift ;;
  esac
done
cd "$ROOT" 2>/dev/null || { echo "cannot cd into $ROOT" >&2; exit 2; }

if [ -n "$ADDED_REF" ]; then
  git merge-base "$ADDED_REF" HEAD >/dev/null 2>&1 \
    || { echo "style-greps: --added $ADDED_REF is not a commit sharing history with HEAD" >&2; exit 2; }
fi

HARD=0
WARN=0
waived() { case ",$WAIVE," in *",$1,"*) return 0 ;; esac; return 1; }
hard() {
  if waived "$1"; then
    WARN=$((WARN+1)); printf 'WARN  %-4s %s  %s (waived by the project)\n' "$1" "$2" "$3"
  else
    HARD=$((HARD+1)); printf 'HARD  %-4s %s  %s\n' "$1" "$2" "$3"
  fi
}
warn() {
  if waived "$1"; then
    WARN=$((WARN+1)); printf 'WARN  %-4s %s  %s (waived by the project)\n' "$1" "$2" "$3"
  else
    WARN=$((WARN+1)); printf 'WARN  %-4s %s  %s\n' "$1" "$2" "$3"
  fi
}

# With --added, keep only findings on lines added since the merge base.
ADDED_SET=""
if [ -n "$ADDED_REF" ]; then
  ADDED_SET="$(mktemp)"
  trap 'rm -f "$ADDED_SET"' EXIT
fi
added_lines() {
  local f="$1"
  if ! git ls-files --error-unmatch "$f" >/dev/null 2>&1 || ! git cat-file -e "$(git merge-base "$ADDED_REF" HEAD):$f" 2>/dev/null; then
    awk -v f="$f" '{print f ":" NR}' "$f"
    return
  fi
  git diff -U0 --merge-base "$ADDED_REF" -- "$f" | awk -v f="$f" '
    /^@@/ {
      split($3, a, ",")
      start = substr(a[1], 2) + 0
      count = (a[2] == "") ? 1 : a[2] + 0
      for (i = 0; i < count; i++) print f ":" (start + i)
    }'
}
is_added() { [ -z "$ADDED_SET" ] || grep -qxF "$1" "$ADDED_SET"; }

# Nearest go.mod, where the project's mock generator configuration lives.
gomod="$(pwd)"
while [ "$gomod" != "/" ] && [ ! -f "$gomod/go.mod" ]; do gomod="$(dirname "$gomod")"; done

# The project generates mocks when it configures mockery or mockgen.
GENERATES_MOCKS=0
has_mockery_config() {
  local f
  for f in .mockery.yaml .mockery.yml mockery.yaml mockery.yml; do
    [ -f "$gomod/$f" ] && return 0
  done
  return 1
}
if has_mockery_config \
  || grep -qE 'vektra/mockery|go\.uber\.org/mock|golang/mock' "$gomod/go.mod" 2>/dev/null \
  || grep -rqE --include='*.go' '//go:generate .*(mockery|mockgen)' "$gomod" 2>/dev/null; then
  GENERATES_MOCKS=1
fi

changed_files() {
  if git rev-parse --is-inside-work-tree >/dev/null 2>&1 && git rev-parse HEAD >/dev/null 2>&1; then
    { git diff --name-only --diff-filter=AMR HEAD; git ls-files --others --exclude-standard; } | sort -u
  else
    find . -type f -name '*.go' -not -path './vendor/*' | sed 's|^\./||' | sort -u
  fi
}

if [ ${#FILES[@]} -eq 0 ]; then
  while IFS= read -r f; do FILES+=("$f"); done < <(changed_files)
fi

TESTS=()
PROD=()
if [ ${#FILES[@]} -gt 0 ]; then
  for f in "${FILES[@]}"; do
    case "$f" in *.go) ;; *) continue ;; esac
    [ -f "$f" ] || continue
    case "$f" in
      */mocks/*|*.pb.go|*.gen.go|*_gen.go|vendor/*|*/vendor/*) continue ;;
    esac
    head -5 "$f" | grep -q 'Code generated' && continue
    case "$f" in
      *_test.go) TESTS+=("$f") ;;
      *) PROD+=("$f") ;;
    esac
  done
fi

ALL=()
[ ${#PROD[@]} -gt 0 ] && ALL+=("${PROD[@]}")
[ ${#TESTS[@]} -gt 0 ] && ALL+=("${TESTS[@]}")

if [ -n "$ADDED_SET" ]; then
  for f in ${ALL[@]+"${ALL[@]}"}; do added_lines "$f"; done >"$ADDED_SET"
fi

if [ ${#ALL[@]} -eq 0 ]; then
  echo "style-greps: no Go files to check"
  exit 0
fi

# scan MODE CODE REGEX MESSAGE FILE...  (MODE is hard or warn)
scan() {
  local mode="$1" code="$2" re="$3" msg="$4"; shift 4
  [ $# -gt 0 ] || return 0
  local line
  while IFS= read -r line; do
    [ -n "$line" ] || continue
    local loc="${line%%:*}"
    local rest="${line#*:}"
    local num="${rest%%:*}"
    is_added "$loc:$num" || continue
    "$mode" "$code" "$loc:$num" "$msg"
  done < <(grep -nHE -- "$re" "$@" 2>/dev/null)
}

# S2 forbidden test file names
for f in "${ALL[@]}"; do
  case "$(basename "$f")" in
    export_test.go|*_internal_test.go) hard S2 "$f" "forbidden test file name; test whitebox in the same package instead" ;;
  esac
done

if [ ${#TESTS[@]} -gt 0 ]; then
  # S3 testify assert in plain tests
  scan hard S3 '\bassert\.[A-Z][A-Za-z]*\(' "use require, assert lets the test continue after a failure" "${TESTS[@]}"
  # S6 single-line table rows
  scan hard S6 '^[[:space:]]*\{[[:space:]]*name:.*\},?[[:space:]]*$' "table row must be a multiline literal" "${TESTS[@]}"
  # S7 hand-written doubles, a failure only where the project generates mocks
  S7RE='^[[:space:]]*(type[[:space:]]+)?(fake|stub|mock)[A-Za-z0-9_]*[[:space:]]+struct[[:space:]]*\{'
  if [ "$GENERATES_MOCKS" -eq 1 ]; then
    scan hard S7 "$S7RE" "hand-written test double; generate the mock" "${TESTS[@]}"
  else
    scan warn S7 "$S7RE" "hand-written test double; no mock generator configured, follow the project's pattern" "${TESTS[@]}"
  fi
  # S9 ticket ids in test names
  scan warn S9 'func Test[A-Za-z0-9_]*[A-Z]{2,}-?[0-9]{3,}|t\.Run\("[^"]*[A-Z]{2,6}-[0-9]{2,6}' "ticket id in a test name; name the behavior" "${TESTS[@]}"
  # S10 bare integer keys
  scan warn S10 '\b[A-Za-z]*(ID|Id):[[:space:]]*[1-9][0-9]*[[:space:]]*[,}]' "bare integer key; use a named constant or factory output" "${TESTS[@]}"
  # S5 time.Now in tests
  scan warn S5 'time\.Now\(\)' "time.Now in a test; inject the clock" "${TESTS[@]}"
fi

if [ ${#PROD[@]} -gt 0 ]; then
  # S11 package doc comments
  scan warn S11 '^// Package [a-z]' "package doc comment; the package name is the documentation" "${PROD[@]}"
fi

# S12 legacy idioms (confirm go.mod version allows the replacement)
scan warn S12 'wg\.Add\(1\)|interface\{\}|errors\.As\(|sort\.Slice\(|time\.Now\(\)\.Sub\(|for [a-z]+ := 0; [a-z]+ < ' "legacy idiom; see go-modern and check go.mod version" "${ALL[@]}"
# S13 function or closure body collapsed onto its signature line
scan hard S13 '^[^/]*func[^{]*\{[^}]*[^[:space:]}][^}]*\}\)?[,)]*[[:space:]]*$' "body collapsed onto the signature line; one statement per line" "${ALL[@]}"

echo "style-greps: ${HARD} hard, ${WARN} warn, ${#ALL[@]} file(s) checked"
[ "$HARD" -eq 0 ]
