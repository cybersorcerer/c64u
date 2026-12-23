#!/bin/bash
# Tests the video window on a real desktop against a real C64 Ultimate.
#
#   run.sh linux|windows VM DEVICE [rate|keys|modes|pad|menu|mouse ...]
#
# VM is what ssh takes (user@host, key login), DEVICE the C64's address as the
# VM sees it. Without test names all of them run. See README.md for what the
# VM needs. Exits non-zero when a check fails.
set -euo pipefail

[ $# -ge 3 ] || { sed -n '2,9s/^# \{0,1\}//p' "$0"; exit 2; }
os=$1 vm=$2 device=$3
shift 3
here=$(cd "$(dirname "$0")" && pwd)
c64u=$(cd "$here/../.." && pwd)
out=$c64u/build/video-window-$os

case $os in
linux)
	[ $# -gt 0 ] || set -- rate keys modes pad menu mouse
	make -C "$c64u" GOOS=linux GOARCH=amd64 CGO_ENABLED=0 BUILD_DIR="$out" "$out/c64u" "$out/c64u-video"
	ssh "$vm" 'mkdir -p /tmp/c64u-vt'
	scp -q "$out/c64u" "$out/c64u-video" "$here/linux.py" "$vm:/tmp/c64u-vt/"
	ssh "$vm" "python3 /tmp/c64u-vt/linux.py $device $*"
	;;
windows)
	[ $# -gt 0 ] || set -- rate keys modes menu mouse
	make -C "$c64u" GOOS=windows GOARCH=amd64 BUILD_DIR="$out" BINARY_NAME=c64u.exe VIDEO_NAME=c64u-video.exe \
		"$out/c64u.exe" "$out/c64u-video.exe"
	# The path stays the same so the firewall asks only once.
	dir=AppData/Local/Temp/c64u-vt
	ssh "$vm" "powershell -NoProfile -Command \"New-Item -ItemType Directory -Force ~/$dir | Out-Null\""
	scp -q "$out/c64u.exe" "$out/c64u-video.exe" "$here/windows.ps1" "$here/start.ps1" "$vm:$dir/"
	ssh "$vm" "powershell -NoProfile -ExecutionPolicy Bypass -File $dir/start.ps1 $device $*"
	;;
*)
	echo "unknown system: $os" >&2
	exit 2
	;;
esac
