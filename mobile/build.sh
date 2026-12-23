#!/usr/bin/env bash
# Builds the G-CATION Android app (build/gcation.apk).
#
#   ./build.sh                          # release APK, talks to the live backend
#   API=http://10.0.2.2:8000 ./build.sh # emulator build against a backend on your computer
#
# Needs Go, the Android SDK + NDK and Java 17+. The script builds the bundled gogio
# (tools/gogio, with the install-updates permission) and the Java update installer.
set -euo pipefail
cd "$(dirname "$0")"

export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
if [[ -z "${JAVA_HOME:-}" && -d /opt/homebrew/opt/openjdk@21 ]]; then
  export JAVA_HOME=/opt/homebrew/opt/openjdk@21
fi

VERSION="${VERSION:-1.0.9.14}"
ARCH="${ARCH:-arm64,arm}"
LDFLAGS="-X gcation/mobile/internal/update.Version=$VERSION"
if [[ -n "${API:-}" ]]; then
  LDFLAGS="$LDFLAGS -X main.defaultAPI=$API"
fi

mkdir -p build

# The Java class that hands a downloaded APK to Android's package installer.
ANDROID_JAR="$(ls -d "$ANDROID_HOME"/platforms/android-* | sort -V | tail -1)/android.jar"
JAVAC="${JAVA_HOME:+$JAVA_HOME/bin/}javac"
JAR="${JAVA_HOME:+$JAVA_HOME/bin/}jar"
rm -rf build/installer-classes
mkdir -p build/installer-classes
"$JAVAC" --release 11 -classpath "$ANDROID_JAR" -d build/installer-classes internal/update/Installer.java
"$JAR" cf internal/update/installer.jar -C build/installer-classes .

# gogio with android.permission.REQUEST_INSTALL_PACKAGES in the manifest.
(cd tools/gogio && go build -o ../../build/gogio .)

args=(-target android -arch "$ARCH" -appid in.gcation.app -name "G-CATION"
  -version "$VERSION" -minsdk 24 -targetsdk 35 -icon appicon.png
  -queries "app.dot.mobile,app.dot.tablet" -o build/gcation.apk)
if [[ -n "$LDFLAGS" ]]; then
  args+=(-ldflags "$LDFLAGS")
fi
# Sign with your own key for the Play Store: SIGNKEY=path/to.keystore SIGNPASS=... ./build.sh
if [[ -n "${SIGNKEY:-}" ]]; then
  args+=(-signkey "$SIGNKEY" -signpass "${SIGNPASS:?set SIGNPASS}")
fi

./build/gogio "${args[@]}" .
echo "Built build/gcation.apk"

# Release builds (live backend) also go on the website's "Download" button and
# publish the version file the app checks for updates.
if [[ -z "${API:-}" ]]; then
  cp build/gcation.apk ../frontend/downloads/gcation.apk
  echo "Copied to frontend/downloads/gcation.apk"
  python3 - "$VERSION" ../frontend/downloads/gcation.apk ../frontend/downloads/version.json <<'PY'
import hashlib, json, os, sys
version, apk, out = sys.argv[1:4]
h = hashlib.sha256()
with open(apk, "rb") as f:
    for chunk in iter(lambda: f.read(1 << 20), b""):
        h.update(chunk)
data = {"version": version, "apk": os.path.basename(apk), "size": os.path.getsize(apk), "sha256": h.hexdigest()}
with open(out, "w") as f:
    json.dump(data, f, indent=2)
    f.write("\n")
PY
  echo "Wrote frontend/downloads/version.json"
fi
