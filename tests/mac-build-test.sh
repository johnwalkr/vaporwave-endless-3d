#!/bin/sh
# Runs scripts/mac-build.sh in a throwaway folder with stand-ins for Xcode, Go and the
# phone, and checks when it builds, when it skips the build, and what it asks.
#
#   sh tests/mac-build-test.sh
#
# It does not build anything or touch a phone, and runs on any system with sh and git.

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/bin" "$T/home" "$T/repo/scripts" "$T/repo/ios" "$T/repo/capi"
cp "$ROOT/scripts/mac-build.sh" "$T/repo/scripts/"

fake() { # name, body
  printf '#!/bin/sh\n%s\n' "$2" > "$T/bin/$1"
  chmod +x "$T/bin/$1"
}
fake go 'echo go'
fake xcodegen 'exit 0'
fake sw_vers 'echo 99'
fake zip 'for a; do case "$a" in *.ipa) : > "$a";; esac; done'
fake security 'cat "$FAKE/expires"'
fake plutil 'cat "$FAKE/expires"'
fake xcodebuild 'case "$*" in *" build"*)
  echo x >> "$FAKE/builds"
  app=ios/build/derived/Build/Products/Release-iphoneos/VaporwaveEndless3D.app
  mkdir -p "$app" && : > "$app/embedded.mobileprovision";; esac'
# The phone: refuses as many times as $FAKE/refuse says, then accepts.
fake xcrun 'n=$(cat "$FAKE/refuse")
echo x >> "$FAKE/installs"
if [ "$n" -gt 0 ]; then echo $((n - 1)) > "$FAKE/refuse"; echo "the device is locked"; exit 1; fi'

cd "$T/repo" || exit 1
printf 'package x\n' > core.go
printf 'module x\n' > go.mod
printf 'readme\n' > README.md
printf 'exit 0\n' > ios/build-go.sh
printf 'ios/build/\n' > .gitignore
git init -q . && git add -A && git -c user.name=t -c user.email=t@example.invalid commit -qm start

export FAKE="$T" HOME="$T/home" VE3D_TEAM=TESTTEAM00 VE3D_ASK=1 PATH="$T/bin:$PATH"
echo 2999-01-01T00:00:00Z > "$T/expires"
echo 0 > "$T/refuse"

FAILED=0
count() { if [ -f "$T/$1" ]; then grep -c x "$T/$1"; else echo 0; fi; }
check() { # what, expected, got
  if [ "$2" = "$3" ]; then echo "ok    $1"; else echo "FAIL  $1 (expected $2, got $3)"; FAILED=1; fi
}
run() { # input for the prompts
  rm -f "$T/builds" "$T/installs"
  printf "$1" | sh scripts/mac-build.sh --pulled > "$T/out" 2>&1
  STATUS=$?
}
asked() { grep -o 'Unlock the iPhone' "$T/out" | wc -l | tr -d ' '; }

run '\n'
check "first run builds" 1 "$(count builds)"
check "first run installs" 1 "$(count installs)"
check "asks to unlock before installing" 1 "$(asked)"
check "first run succeeds" 0 "$STATUS"

run '\n'
check "nothing changed: no build" 0 "$(count builds)"
check "nothing changed: still installs" 1 "$(count installs)"
check "nothing changed: still asks" 1 "$(asked)"

echo more >> README.md
run '\n'
check "only the README changed: no build" 0 "$(count builds)"

echo '// edit' >> core.go
run '\n'
check "source changed: builds" 1 "$(count builds)"

echo 2000-01-01T00:00:00Z > "$T/expires"
run '\n'
check "signature expired: builds" 1 "$(count builds)"
echo 2999-01-01T00:00:00Z > "$T/expires"

export VE3D_REBUILD=1
run '\n'
check "VE3D_REBUILD=1: builds" 1 "$(count builds)"
unset VE3D_REBUILD

echo 1 > "$T/refuse"
run '\n\n'
check "locked phone: tries again" 2 "$(count installs)"
check "locked phone: asks again" 2 "$(asked)"
check "locked phone, then unlocked: succeeds" 0 "$STATUS"

echo 9 > "$T/refuse"
run '\n'
check "gives up when there is no more input" 1 "$STATUS"

[ "$FAILED" = 0 ] && echo "All passed." || { echo "Last output:"; cat "$T/out"; }
exit $FAILED
