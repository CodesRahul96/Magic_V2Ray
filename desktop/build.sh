#!/bin/sh
# Usage: desktop/build.sh [windows|linux] -> desktop/dist/<os>-amd64/
set -e
cd "$(dirname "$0")"
os=${1:-windows}
out=$PWD/dist/$os-amd64
ext=; [ "$os" = windows ] && ext=.exe
mkdir -p "$out"
gui=; [ "$os" = windows ] && gui="-H windowsgui"
if [ "$os" = windows ]; then
    go mod download golang.org/x/sys github.com/wailsapp/go-webview2
fi
cgo=0
[ "$os" = linux ] && cgo=1
GOOS=$os GOARCH=amd64 CGO_ENABLED=$cgo go build -mod=mod -trimpath -ldflags="$gui" -o "$out/magicv2ray-pc$ext" .
(cd ../core/xray-core && GOOS=$os GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$out/xray$ext" ./main)
cp -r ../app/src/main/assets/webroot "$out/"
cp ../module/bin/geoip.dat ../module/bin/geosite.dat "$out/"
if [ "$os" = linux ] && [ -f ../app/src/main/res/drawable-nodpi/module_icon.png ]; then
    cp ../app/src/main/res/drawable-nodpi/module_icon.png "$out/magicv2ray.png"
fi
echo "Done: $out"
if [ "$os" = windows ]; then
    if [ ! -f "$out/wintun.dll" ]; then
        echo "Put wintun.dll (amd64, https://www.wintun.net) in $out, then run this again for the installer."
    elif command -v makensis >/dev/null; then
        makensis -V2 -DVERSION="${MV_VERSION:-0.1}" -DSRC="$out" -DOUT="$PWD/dist/MagicV2Ray-Setup.exe" installer.nsi
    else
        echo "Install NSIS (makensis) to build the installer."
    fi
fi
