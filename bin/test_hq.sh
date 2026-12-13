#!/bin/bash
# Tests for bin/hq against a fake board app, another fake tool and a fake go. Nothing real is run.
# Usage: bin/test_hq.sh [scratch dir]
set -u; fail=0
T="$(mktemp -d "${1:-${TMPDIR:-/tmp}}/hq-test.XXXXXX")" || exit 1
trap 'rm -rf "$T"' EXIT
T="$(cd "$T" && pwd)" || exit 1
mkdir -p "$T"/{repo/bin,repo/cmd/hq,repo/internal,fakebin,elsewhere}
HQ="$(cd "$(dirname "$0")" && pwd)/hq"
ok(){ if eval "$2"; then echo "PASS $1"; else echo "FAIL $1"; fail=1; fi; }
L="$T/calls.log"; : > "$L"

# The fake board app and the other tool write how they were called.
printf '#!/bin/bash\necho "tui $*" >> %q\n' "$L" > "$T/repo/hq"; chmod +x "$T/repo/hq"
printf '#!/bin/bash\necho "cli $*" >> %q\n' "$L" > "$T/cli"; chmod +x "$T/cli"
# A fake go: records the build and writes a new fake app.
printf '#!/bin/bash\necho "go $* in $PWD" >> %q\nprintf "#!/bin/bash\\necho \\"tui \\$*\\" >> %q\\n" > hq; chmod +x hq\n' \
  "$L" "$L" > "$T/fakebin/go"; chmod +x "$T/fakebin/go"
echo 'package main' > "$T/repo/cmd/hq/main.go"; touch -t 202601010000 "$T/repo/cmd/hq/main.go"
cp "$HQ" "$T/repo/bin/hq"; ln -s "$T/repo/bin/hq" "$T/fakebin/hq"
export HQ_CLI="$T/cli" PATH="$T/fakebin:$PATH"
run(){ : > "$L"; (cd "$T/elsewhere" && hq "$@") >/dev/null 2>&1; }

run;                                   ok "bare hq opens the board"            '[ "$(cat "$L")" = "tui " ]'
run -every 5s;                         ok "flags go to the board"              '[ "$(cat "$L")" = "tui -every 5s" ]'
run list --all;                        ok "a word runs the other tool"         '[ "$(cat "$L")" = "cli list --all" ]'
run report;                            ok "hq report is the other tool"        '[ "$(cat "$L")" = "cli report" ]'
ok "no build when the app is newer than the code" '! grep -q "^go " "$L"'

sleep 1; touch "$T/repo/cmd/hq/main.go"
run;                                   ok "newer code rebuilds, then opens"    'grep -q "^go build -o .*/hq ./cmd/hq in $T/repo$" "$L" && tail -1 "$L" | grep -qx "tui "'
rm "$T/repo/hq"
run;                                   ok "a missing app is built"             'grep -q "^go build" "$L" && tail -1 "$L" | grep -qx "tui "'
sleep 1; touch "$T/repo/cmd/hq/main.go"
run report;                            ok "the other tool never builds"         '[ "$(cat "$L")" = "cli report" ]'

# Without HQ_CLI a word is refused, and nothing runs.
: > "$L"; out="$(cd "$T/elsewhere" && HQ_CLI= hq report 2>&1)"; code=$?
ok "a word without HQ_CLI is refused"   '[ "$code" = 2 ] && [ ! -s "$L" ] && echo "$out" | grep -q "unknown command .report."'

exit $fail
