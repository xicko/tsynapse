#!/bin/sh
state=$(dirname "$0")
printf '%s\n' "$*" >>"$state/calls"

name=
for word; do name=$word; done

case "$1 $2" in
  "image inspect")
    [ -f "$state/no-image" ] && exit 1
    echo sha256:1
    exit 0
    ;;
  "network inspect")
    echo 172.30.0.1
    exit 0
    ;;
  "container inspect")
    [ -f "$state/running-$name" ] || exit 1
    cat "$state/running-$name"
    exit 0
    ;;
esac

case "$1" in
  run)
    while [ $# -gt 0 ]; do
      case "$1" in
        --name) name=$2 ;;
        --volume) cp "${2%%:*}/app.apk" "$state/started" ;;
      esac
      shift
    done
    if [ -f "$state/crash" ]; then
      echo "false false" >"$state/running-$name"
    else
      echo "true false 172.30.0.2" >"$state/running-$name"
    fi
    ;;
  logs)
    [ -f "$state/running-$name" ] || exit 1
    if [ -f "$state/log" ]; then
      cat "$state/log"
    elif [ -f "$state/crash" ]; then
      echo "FATAL EXCEPTION: main"
    else
      echo "[apksim] first-frame 10 ms"
    fi
    ;;
  rm)
    rm -f "$state/running-$name"
    ;;
  ps)
    cat "$state/left" 2>/dev/null
    exit 0
    ;;
esac
