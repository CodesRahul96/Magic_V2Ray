#!/bin/sh
# Install Magic V2Ray PC on Linux (Ubuntu / Zorin OS).
set -e
cd "$(dirname "$0")"
src="$PWD/dist/linux-amd64"
dest="/opt/magic-v2ray"

if [ ! -x "$src/magicv2ray-pc" ] || [ ! -x "$src/xray" ]; then
    echo "Build first with: desktop/build.sh linux" >&2
    exit 1
fi

if [ "$(id -u)" -ne 0 ]; then
    exec sudo "$0" "$@"
fi

rm -rf "$dest"
mkdir -p "$dest"
cp -r "$src"/* "$dest/"
chmod 755 "$dest/magicv2ray-pc" "$dest/xray"

if command -v setcap >/dev/null 2>&1; then
    setcap cap_net_admin,cap_net_bind_service,cap_net_raw+eip "$dest/xray"
    echo "Applied CAP_NET_ADMIN, CAP_NET_BIND_SERVICE, CAP_NET_RAW to $dest/xray"
else
    echo "Warning: setcap not found; run magicv2ray-pc with sudo for TUN mode." >&2
fi

ln -sf "$dest/magicv2ray-pc" /usr/local/bin/magicv2ray-pc

if [ -f "$dest/magicv2ray.png" ]; then
    rm -f /usr/share/icons/hicolor/256x256/apps/magic-v2ray.png
    install -Dm644 "$dest/magicv2ray.png" /usr/share/icons/hicolor/512x512/apps/magic-v2ray.png
    install -Dm644 "$dest/magicv2ray.png" /usr/share/pixmaps/magic-v2ray.png
    command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -f /usr/share/icons/hicolor >/dev/null 2>&1 || true
fi

cat <<'EOF' > /usr/share/applications/magic-v2ray.desktop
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
chmod 644 /usr/share/applications/magic-v2ray.desktop
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database /usr/share/applications >/dev/null 2>&1 || true

mkdir -p /etc/xdg/autostart
cat <<'EOF' > /etc/xdg/autostart/magic-v2ray.desktop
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
chmod 644 /etc/xdg/autostart/magic-v2ray.desktop

echo "Installed Magic V2Ray to $dest"
echo "Run 'magicv2ray-pc' from terminal or launch 'Magic V2Ray' from the app menu."
