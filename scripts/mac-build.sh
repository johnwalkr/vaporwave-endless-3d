#!/bin/sh
# Builds the iPhone app on the Mac and installs it on the phone, in one step.
#
#   sh scripts/mac-build.sh
#
# What it does:
#   1. gets the latest code (git pull), then starts again so it runs the newest copy of itself
#   2. builds the Go core and generates the Xcode project (ios/build-go.sh, xcodegen)
#   3. builds and signs the app, and packs it as an IPA in ios/build/
#      Steps 2 and 3 are skipped when the app is already built from the same source and
#      its signature has more than 2 days left.
#   4. saves everything the build printed to build.log in the iCloud Drive folder
#      "macos-logs/vaporwave-endless-3d", where it can be read from the Windows PC
#   5. says whether the build worked, or prints the first errors
#   6. asks you to unlock the iPhone and press Enter, then installs the app. If that fails
#      it asks again. The result is saved to install.log in the same iCloud Drive folder.
#
# Settings, only needed when the defaults do not fit:
#   VE3D_PHONE  the phone's name (default "jphone"):
#                   VE3D_PHONE="My iPhone" sh scripts/mac-build.sh
#   VE3D_TEAM   the Apple Team ID that signs the app. By default it is read from the
#               "Apple Development" certificate in the Mac's keychain:
#                   VE3D_TEAM=ABCDE12345 sh scripts/mac-build.sh
#   VE3D_REBUILD=1  build even when the app is already built:
#                   VE3D_REBUILD=1 sh scripts/mac-build.sh
#
# Needs Xcode (signed in to an Apple ID under Settings > Accounts), Go and Homebrew.

set -u

SELF="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"
cd "$(dirname "$SELF")/.." || exit 1
PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin:$HOME/go/bin"
export PATH

if [ "${1:-}" != "--pulled" ]; then
  echo "Getting the latest code..."
  git pull --ff-only || { echo "Could not get the latest code (git pull failed). Nothing was built."; exit 1; }
  exec sh "$SELF" --pulled
fi

command -v go >/dev/null || { echo "Go is not installed. Run: brew install go"; exit 1; }
command -v xcodegen >/dev/null || { echo "Installing XcodeGen..."; brew install xcodegen || exit 1; }

TEAM="${VE3D_TEAM:-}"
if [ -z "$TEAM" ]; then
  TEAM="$(security find-certificate -a -c "Apple Development" -p 2>/dev/null | openssl x509 -noout -subject 2>/dev/null |
    sed -n 's/.*OU *= *\([A-Z0-9]\{10\}\).*/\1/p' | head -1)"
fi
if [ -z "$TEAM" ]; then
  echo "Could not find the Apple Team ID that signs the app. Nothing was built."
  echo "Find it in Xcode > Settings > Accounts (or at developer.apple.com > Membership), then run:"
  echo "    VE3D_TEAM=ABCDE12345 sh scripts/mac-build.sh"
  exit 1
fi

OUT="$HOME/Library/Mobile Documents/com~apple~CloudDocs/macos-logs/vaporwave-endless-3d"
LOG="$OUT/build.log"
BUILD="ios/build"
APP="$BUILD/derived/Build/Products/Release-iphoneos/VaporwaveEndless3D.app"
IPA="$BUILD/VaporwaveEndless3D.ipa"
STAMP="$BUILD/built-from.txt"
mkdir -p "$OUT" || { echo "Could not reach iCloud Drive at: $OUT"; exit 1; }

# A fingerprint of everything the app is built from, including edits not yet committed,
# so that a change to the README alone does not cause a new build.
source_id() {
  {
    echo "team $TEAM"
    git ls-files -z --cached --others --exclude-standard -- go.mod go.sum ':(glob)*.go' capi ios |
      xargs -0 shasum 2>/dev/null
  } | shasum | cut -d' ' -f1
}

# True when the built app's signature is good for more than 2 days.
signature_lasts() {
  profile="$APP/embedded.mobileprovision"
  [ -f "$profile" ] || return 1
  security cms -D -i "$profile" > "$BUILD/profile.plist" 2>/dev/null || return 1
  expires="$(plutil -extract ExpirationDate raw -o - "$BUILD/profile.plist" 2>/dev/null)" || return 1
  [ -n "$expires" ] || return 1
  soon="$(date -u -v+2d '+%Y-%m-%dT%H:%M:%SZ' 2>/dev/null || date -u -d '+2 days' '+%Y-%m-%dT%H:%M:%SZ')"
  expr "$expires" ">" "$soon" >/dev/null
}

# Asks for the phone to be unlocked, installs, and asks again when it fails.
install_app() {
  PHONE="${VE3D_PHONE:-jphone}"
  while :; do
    echo
    if [ -t 0 ] || [ "${VE3D_ASK:-}" = "1" ]; then
      printf '\a>>> Unlock the iPhone "%s" and leave it plugged in, then press Enter (Ctrl-C to stop): ' "$PHONE"
      read -r answer || { echo; echo "NOT installed."; return 1; }
      ask=1
    else
      echo "The iPhone \"$PHONE\" must be plugged in and unlocked."
      ask=0
    fi
    echo "Installing on the iPhone \"$PHONE\"..."
    if xcrun devicectl device install app --device "$PHONE" "$IPA" > "$OUT/install.log" 2>&1; then
      echo "Installed. Open Vaporwave 3D on the phone; your settings are kept."
      return 0
    fi
    echo "NOT installed. What the Mac said:"
    echo "----------------------------------------------------------------"
    tail -15 "$OUT/install.log"
    echo "----------------------------------------------------------------"
    echo "For a phone with another name: VE3D_PHONE=\"My iPhone\" sh scripts/mac-build.sh"
    [ "$ask" = "1" ] || return 1
  done
}

WANT="$(source_id)"
if [ "${VE3D_REBUILD:-}" != "1" ] && [ -f "$IPA" ] && [ "$(cat "$STAMP" 2>/dev/null)" = "$WANT" ] && signature_lasts; then
  echo "Already built from this source, so not building again."
  echo "The app is here: $IPA"
  echo "(To build anyway: VE3D_REBUILD=1 sh scripts/mac-build.sh)"
  install_app
  exit $?
fi

echo "Building. This takes a few minutes and prints nothing until it is done..."
rm -rf "$APP" "$IPA" "$STAMP"
{
  echo "Vaporwave Endless 3D iPhone build"
  echo "when:   $(date '+%Y-%m-%d %H:%M:%S')"
  echo "commit: $(git log --oneline -1)"
  echo "macOS:  $(sw_vers -productVersion 2>&1)"
  echo "Xcode:  $(xcodebuild -version 2>&1 | tr '\n' ' ')"
  echo "go:     $(go version 2>&1)"
  echo "team:   $TEAM"
  echo
  echo "===== Go core ====="
  bash ios/build-go.sh &&
    echo && echo "===== Xcode project =====" &&
    (cd ios && xcodegen generate) &&
    echo && echo "===== build =====" &&
    xcodebuild -project ios/VaporwaveEndless3D.xcodeproj -scheme VaporwaveEndless3D \
      -configuration Release -destination "generic/platform=iOS" \
      -derivedDataPath "$BUILD/derived" -allowProvisioningUpdates \
      DEVELOPMENT_TEAM="$TEAM" build &&
    echo && echo "===== IPA =====" &&
    rm -rf "$BUILD/ipa" && mkdir -p "$BUILD/ipa/Payload" &&
    cp -R "$APP" "$BUILD/ipa/Payload/" &&
    (cd "$BUILD/ipa" && zip -qry ../VaporwaveEndless3D.ipa Payload) &&
    rm -rf "$BUILD/ipa" && ls -l "$IPA"
  echo "BUILD EXIT CODE: $?"
} > "$LOG" 2>&1

CODE="$(grep 'BUILD EXIT CODE' "$LOG" | tail -1 | sed 's/.*: //')"

echo
if [ "$CODE" = "0" ] && [ -f "$IPA" ]; then
  echo "Build worked."
  echo "This build: $(git log -1 --format='%h, %cd' --date='format:%Y-%m-%d %H:%M')."
  echo "The app is here: $IPA"
  echo "$WANT" > "$STAMP"
  INSTALLED=0
  install_app || INSTALLED=1
else
  echo "Build FAILED (exit code ${CODE:-unknown}). The first errors:"
  echo "----------------------------------------------------------------"
  grep -n -E "^error|error:|\*\* BUILD FAILED|No profiles|No Account for Team|requires a development team|requires a provisioning profile|Signing for" "$LOG" | head -20
  echo "----------------------------------------------------------------"
fi
echo "The full log is in iCloud Drive, folder \"macos-logs/vaporwave-endless-3d\", file build.log."
[ "$CODE" = "0" ] && [ "${INSTALLED:-0}" = "0" ]
