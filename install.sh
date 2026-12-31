#!/bin/sh
set -eu
cd "$(dirname "$0")"
bin="$HOME/.local/bin"
apps="$HOME/.local/share/applications"
mkdir -p "$bin" "$apps"
install -m 755 aisweep "$bin/aisweep"
cat > "$apps/aisweep.desktop" <<EOF
[Desktop Entry]
Name=AISweep
Type=Application
Terminal=true
Exec="$bin/aisweep" -web
Categories=Utility;
EOF
if [ "${1:-}" = "--weekly" ]; then
  dir="$HOME/.config/systemd/user"
  mkdir -p "$dir"
  cat > "$dir/aisweep.service" <<'EOF'
[Unit]
Description=AISweep weekly cleanup
[Service]
Type=oneshot
ExecStart=%h/.local/bin/aisweep -tool files -days 90 -keep 10 -backup -delete
EOF
  cat > "$dir/aisweep.timer" <<'EOF'
[Unit]
Description=AISweep weekly cleanup
[Timer]
OnCalendar=Sun *-*-* 10:00:00
[Install]
WantedBy=timers.target
EOF
  systemctl --user daemon-reload
  systemctl --user enable --now aisweep.timer
fi
