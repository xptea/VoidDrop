#!/bin/sh
# Installs VoidDrop for servers: a Linux computer with no screen, such as a
# VPS or a Raspberry Pi. It installs the voiddrop command, runs `voiddrop
# serve` as a service that starts on boot, and updates it once a day.
#
#   curl -fsSL https://github.com/xptea/voiddrop/releases/latest/download/install-server.sh | sh
#
# As root it installs for the whole system (/usr/local/bin, a system
# service); as another user, for that user (~/.local/bin, a user service).
# VOIDDROP_NO_AUTO_UPDATE=1 skips the daily update; VOIDDROP_NO_SERVICE=1
# installs the command only.
set -eu

repo=xptea/voiddrop
latest="${VOIDDROP_RELEASE_URL:-https://github.com/$repo/releases/latest/download}"

say() { printf '%s\n' "$*"; }
fail() { printf 'voiddrop: %s\n' "$*" >&2; exit 1; }

[ "$(uname -s)" = Linux ] || fail "this installs VoidDrop for Linux servers. For a desktop, see https://github.com/$repo"
case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "no server version for $(uname -m) yet" ;;
esac
for tool in curl tar; do
	command -v "$tool" >/dev/null 2>&1 || fail "$tool is needed"
done

manifest=$(curl -fsSL "$latest/server-update-linux-$arch.json") || fail "couldn't read the newest release"
url=$(printf '%s\n' "$manifest" | sed -n 's/.*"url": *"\([^"]*\)".*/\1/p' | head -n 1)
version=$(printf '%s\n' "$manifest" | sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' | head -n 1)
[ -n "$url" ] || fail "the newest release has no server version"

if [ "$(id -u)" = 0 ]; then
	system=1
	bin=/usr/local/bin
else
	system=
	bin="$HOME/.local/bin"
fi

say "Installing voiddrop $version into $bin…"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$url" -o "$tmp/voiddrop.tar.gz" || fail "couldn't download $url"
tar -xzf "$tmp/voiddrop.tar.gz" -C "$tmp" voiddrop
mkdir -p "$bin"
install -m 755 "$tmp/voiddrop" "$bin/voiddrop"

if ! command -v tailscale >/dev/null 2>&1; then
	say ""
	say "Tailscale isn't installed: VoidDrop needs it. https://tailscale.com/download/linux"
fi

if [ "${VOIDDROP_NO_SERVICE:-}" = 1 ]; then
	say "Installed. Start it with: $bin/voiddrop serve"
	exit 0
fi
if ! command -v systemctl >/dev/null 2>&1 || [ ! -d /run/systemd/system ]; then
	say ""
	say "No systemd here: start it yourself with: $bin/voiddrop serve"
	exit 0
fi

# The service, and the daily update.
if [ -n "$system" ]; then
	units=/etc/systemd/system
	ctl="systemctl"
	target=multi-user.target
	home_line="Environment=HOME=/root"
else
	units="$HOME/.config/systemd/user"
	ctl="systemctl --user"
	target=default.target
	home_line=""
fi
mkdir -p "$units"
cat >"$units/voiddrop.service" <<EOF
[Unit]
Description=VoidDrop: receive files and text from your devices over Tailscale
After=network-online.target tailscaled.service
Wants=network-online.target

[Service]
ExecStart=$bin/voiddrop serve
Restart=always
RestartSec=5
$home_line

[Install]
WantedBy=$target
EOF
cat >"$units/voiddrop-update.service" <<EOF
[Unit]
Description=Update VoidDrop

[Service]
Type=oneshot
ExecStart=$bin/voiddrop update --quiet
$home_line
EOF
cat >"$units/voiddrop-update.timer" <<EOF
[Unit]
Description=Update VoidDrop once a day

[Timer]
OnCalendar=daily
RandomizedDelaySec=1h
Persistent=true

[Install]
WantedBy=timers.target
EOF

$ctl daemon-reload
$ctl enable voiddrop.service >/dev/null 2>&1
$ctl restart voiddrop.service
if [ "${VOIDDROP_NO_AUTO_UPDATE:-}" = 1 ]; then
	$ctl disable --now voiddrop-update.timer >/dev/null 2>&1 || true
else
	$ctl enable --now voiddrop-update.timer >/dev/null 2>&1 || true
fi

if [ -z "$system" ]; then
	# A user service runs only while you're logged in, unless lingering is
	# on: then it starts on boot and keeps running after you log out.
	me=$(id -un)
	if [ "$(loginctl show-user "$me" -p Linger --value 2>/dev/null)" != yes ]; then
		if ! loginctl enable-linger "$me" >/dev/null 2>&1; then
			if command -v sudo >/dev/null 2>&1 && [ -r /dev/tty ]; then
				say ""
				say "To start on boot and keep running after you log out, VoidDrop needs sudo once:"
				sudo loginctl enable-linger "$me" </dev/tty || true
			fi
		fi
		if [ "$(loginctl show-user "$me" -p Linger --value 2>/dev/null)" != yes ]; then
			say ""
			say "VoidDrop runs only while you're logged in. To start it on boot, run: sudo loginctl enable-linger $me"
		fi
	fi
	case ":$PATH:" in
		*":$bin:"*) ;;
		*) say "" ; say "Add $bin to your PATH to run voiddrop by name." ;;
	esac
fi

say ""
say "VoidDrop $version is running. It shows up in the VoidDrop app on your other computers."
say "Sends land in ~/VoidDrop. Try: voiddrop devices"
say "If this server is tagged in Tailscale, let your own devices in with: voiddrop allow you@example.com"
