#!/bin/sh
# Build a .deb installer package for Debian / Ubuntu / Zorin OS (amd64).
set -e
cd "$(dirname "$0")"
ver="${MV_VERSION:-8.0.1}"
src="$PWD/dist/linux-amd64"
pkg="/tmp/magic-v2ray-deb-$$"

if [ ! -x "$src/magicv2ray-pc" ] || [ ! -x "$src/xray" ]; then
    echo "Building Linux binaries first..."
    ./build.sh linux
fi

rm -rf "$pkg"
mkdir -p "$pkg/DEBIAN" "$pkg/opt/magic-v2ray" "$pkg/usr/local/bin" \
         "$pkg/usr/share/applications" "$pkg/etc/xdg/autostart" \
         "$pkg/usr/share/icons/hicolor/512x512/apps" "$pkg/usr/share/pixmaps"

cp -r "$src"/* "$pkg/opt/magic-v2ray/"
chmod 755 "$pkg/opt/magic-v2ray/magicv2ray-pc" "$pkg/opt/magic-v2ray/xray"
ln -sf /opt/magic-v2ray/magicv2ray-pc "$pkg/usr/local/bin/magicv2ray-pc"

if [ -f "$pkg/opt/magic-v2ray/magicv2ray.png" ]; then
    cp "$pkg/opt/magic-v2ray/magicv2ray.png" "$pkg/usr/share/icons/hicolor/512x512/apps/magic-v2ray.png"
    cp "$pkg/opt/magic-v2ray/magicv2ray.png" "$pkg/usr/share/pixmaps/magic-v2ray.png"
fi

cat <<'EOF' > "$pkg/usr/share/applications/magic-v2ray.desktop"
[Desktop Entry]
Type=Application
Name=Magic V2Ray
Comment=Magic V2Ray PC Client
Exec=/usr/local/bin/magicv2ray-pc
Icon=/opt/magic-v2ray/magicv2ray.png
Terminal=false
Categories=Network;Utility;
StartupNotify=true
StartupWMClass=magic-v2ray
EOF

cat <<'EOF' > "$pkg/etc/xdg/autostart/magic-v2ray.desktop"
[Desktop Entry]
Type=Application
Name=Magic V2Ray
Comment=Magic V2Ray PC Client (Auto-start)
Exec=/usr/local/bin/magicv2ray-pc -autoconnect
Icon=/opt/magic-v2ray/magicv2ray.png
Terminal=false
X-GNOME-Autostart-enabled=true
StartupWMClass=magic-v2ray
EOF

cat <<EOF > "$pkg/DEBIAN/control"
Package: magic-v2ray
Version: $ver
Section: net
Priority: optional
Architecture: amd64
Depends: libgtk-3-0, libwebkit2gtk-4.1-0, libcap2-bin
Maintainer: Rahul Misal <codesrahul96@gmail.com>
Description: Magic V2Ray Desktop Client powered by Xray-core
 Modern native GTK3 + WebKit2GTK proxy manager with TUN and System Proxy modes.
EOF

cat <<'EOF' > "$pkg/DEBIAN/postinst"
#!/bin/sh
set -e
if command -v setcap >/dev/null 2>&1; then
    setcap cap_net_admin,cap_net_bind_service,cap_net_raw+eip /opt/magic-v2ray/xray || true
fi
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f /usr/share/icons/hicolor >/dev/null 2>&1 || true
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
EOF
chmod 755 "$pkg/DEBIAN" "$pkg/DEBIAN/postinst"

dpkg-deb --build --root-owner-group "$pkg" "$PWD/dist/magic-v2ray_${ver}_amd64.deb"
rm -rf "$pkg"
echo "Built: $PWD/dist/magic-v2ray_${ver}_amd64.deb"
