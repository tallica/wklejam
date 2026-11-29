#!/bin/sh
# Render build/icons/*.svg into build/darwin/icon.icns and
# cmd/wklejam/menubar.png, both committed so a build needs no renderer.
set -eu

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
swiftc -O scripts/icons.swift -o "$tmp/render"

set=$tmp/icon.iconset
mkdir "$set"
for s in 16 32 128 256 512; do
	"$tmp/render" build/icons/app.svg "$set/icon_${s}x${s}.png" "$s"
	"$tmp/render" build/icons/app.svg "$set/icon_${s}x${s}@2x.png" $((s * 2))
done
iconutil -c icns -o build/darwin/icon.icns "$set"

# Wails sizes the image to the menu bar's height, 22 pt; 66 px is 3x that.
"$tmp/render" build/icons/menubar.svg cmd/wklejam/menubar.png 66
