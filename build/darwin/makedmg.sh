#!/usr/bin/env bash
# Sign Toolbarr.app, build Toolbarr.dmg, notarize, and staple.
# This only works on macOS.
set -euo pipefail

APP=build/bin/Toolbarr.app
DMG=build/bin/Toolbarr.dmg
ENTITLEMENTS=build/darwin/entitlements.plist

if [ -z "${MACOS_SIGN_IDENTITY:-}" ]; then
  echo "MACOS_SIGN_IDENTITY unset" >&2
  exit 1
fi
if [ -z "${MACOS_NOTARY_PROFILE_NAME:-}" ]; then
  echo "MACOS_NOTARY_PROFILE_NAME unset" >&2
  exit 1
fi
if [ ! -d "${APP}" ]; then
  echo "${APP} missing" >&2
  exit 1
fi

echo "==> Signing App."
codesign --force --options runtime --timestamp \
  --sign "${MACOS_SIGN_IDENTITY}" \
  "${APP}/Contents/MacOS/Toolbarr"
codesign --force --options runtime --timestamp \
  --sign "${MACOS_SIGN_IDENTITY}" \
  --entitlements "${ENTITLEMENTS}" \
  "${APP}"
codesign --verify --deep --strict "${APP}"

echo "==> Creating DMG."
mkdir -p build/bin
hdiutil create "${DMG}" -srcfolder "${APP}" -ov
codesign --force --timestamp --sign "${MACOS_SIGN_IDENTITY}" "${DMG}"

echo "==> Notarizing DMG."
notary_args=(submit "${DMG}" --keychain-profile "${MACOS_NOTARY_PROFILE_NAME}" --wait)
if [ -n "${KEYCHAIN_PATH:-}" ]; then
  notary_args+=(--keychain "${KEYCHAIN_PATH}")
fi
xcrun notarytool "${notary_args[@]}"

echo "==> Stapling DMG."
ok=0
for attempt in 1 2 3 4 5; do
  if xcrun stapler staple "${DMG}"; then
    ok=1
    break
  fi
  if [ "${attempt}" -eq 5 ]; then
    break
  fi
  echo "stapler attempt ${attempt} failed; waiting for Apple ticket"
  sleep 20
done
if [ "${ok}" -ne 1 ]; then
  exit 1
fi

echo "==> Finished."
