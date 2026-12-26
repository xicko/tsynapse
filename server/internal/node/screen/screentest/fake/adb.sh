#!/bin/sh
folder=$(dirname "$0")
case "$*" in
  version)
    echo "Version 34.0.4-debian"
    exit
    ;;
  "-L localfilesystem:"*" server nodaemon")
    ln -s "$folder/phone.sock" "${2#localfilesystem:}"
    echo "$ADB_BURST_MODE$ADB_USB$ADB_MDNS" >>"$folder/starts"
    exec sleep 600
    ;;
esac
exit 1
