#!/bin/sh
FAKE_PHONE=$(dirname "$0")
export FAKE_PHONE
tools=$(dirname "$(readlink "$0")")/device
case "$*" in
  version)
    cat "$FAKE_PHONE/version"
    exit
    ;;
  "-L localfilesystem:"*" server nodaemon")
    ln -s "$FAKE_PHONE/server.sock" "${2#localfilesystem:}"
    while [ -e "$FAKE_PHONE/server.sock" ]; do
      sleep 0.2
    done
    exit
    ;;
esac
printf '%s\n' "$*" >>"$FAKE_PHONE/calls"
if [ -z "$ADB_SERVER_SOCKET" ]; then
  printf '%s\n' "$*" >>"$FAKE_PHONE/usual-server"
fi

if [ "$1" = -s ] || [ "$1" = -t ]; then
  shift 2
fi

case "$1" in
  devices)
    echo "* daemon not running; starting now at tcp:5037" >&2
    echo "* daemon started successfully" >&2
    while [ -f "$FAKE_PHONE/held-lists" ]; do
      sleep 0.05
    done
    if [ -f "$FAKE_PHONE/devices" ]; then
      cat "$FAKE_PHONE/devices"
    else
      echo "List of devices attached"
    fi
    ;;
  connect)
    cat "$FAKE_PHONE/connect"
    if [ -f "$FAKE_PHONE/devices-after-connect" ]; then
      mv "$FAKE_PHONE/devices-after-connect" "$FAKE_PHONE/devices"
    fi
    ;;
  pair)
    printf 'Enter pairing code: '
    read -r code
    printf '%s\n' "$code" >>"$FAKE_PHONE/codes"
    cat "$FAKE_PHONE/pair"
    grep -q '^Successfully' "$FAKE_PHONE/pair"
    ;;
  disconnect)
    if [ -f "$FAKE_PHONE/devices-after-disconnect" ]; then
      sleep 0.2
      mv "$FAKE_PHONE/devices-after-disconnect" "$FAKE_PHONE/devices"
    fi
    echo "disconnected $2"
    ;;
  shell)
    shift
    if [ "$1" = -t ]; then
      shift
    fi
    if [ $# = 0 ]; then
      PATH="$tools:$PATH" exec sh
    fi
    PATH="$tools:$PATH" exec sh -c "$*"
    ;;
  exec-out)
    shift
    if [ "$*" = "screencap -p" ] && [ -f "$FAKE_PHONE/screen.png" ]; then
      cat "$FAKE_PHONE/screen.png"
    fi
    if [ "$*" = "uiautomator dump /dev/tty" ] && [ -f "$FAKE_PHONE/dump" ]; then
      cat "$FAKE_PHONE/dump"
    fi
    ;;
  install)
    for file; do :; done
    if [ -f "$FAKE_PHONE/install-failure" ]; then
      cat "$FAKE_PHONE/install-failure"
      exit 1
    fi
    cat "$file" >"$FAKE_PHONE/$(basename "$file" .apk)"
    echo "Performing Streamed Install"
    echo "Success"
    ;;
  push)
    cat "$2" >"$FAKE_PHONE/pushed"
    echo "$3: 1 file pushed" | tee "$FAKE_PHONE/pushed-to"
    ;;
  logcat)
    echo "$$" >"$FAKE_PHONE/logcat"
    line=0
    while :; do
      line=$((line + 1))
      echo "line $line."
      sleep 0.05
    done
    ;;
  *)
    echo "adb: unknown command $1" >&2
    exit 1
    ;;
esac
