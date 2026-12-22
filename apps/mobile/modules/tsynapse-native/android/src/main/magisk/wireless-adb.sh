port=5555
port_in_hex=15B3
chain=tsynapse_adb
module=tsynapse-wireless-adb
app=com.xicko.tsynapse
adb=/data/adb
kept=$adb/tsynapse-wireless-adb
turn=/dev/tsynapse-wireless-adb
result=failed

wait_until() {
  left=$1
  shift
  until "$@"; do
    [ "$left" -gt 0 ] || return 1
    left=$((left - 1))
    sleep 1
  done
}

take_turn() {
  mkdir "$turn"
}

has_value() {
  [ "$(getprop "$1")" = "$2" ]
}

is_listening() {
  cat /proc/net/tcp /proc/net/tcp6 | grep -q ":$port_in_hex [0-9A-F]*:0000 0A "
}

is_silent() {
  ! is_listening
}

is_tailnet_address() {
  case $1 in
  *[!0-9.]*) return 1 ;;
  100.*.*.*) return 0 ;;
  *) return 1 ;;
  esac
}

remove_limit() {
  for tables in iptables ip6tables; do
    while "$tables" -w -D INPUT -p tcp --dport "$port" -j "$chain"; do :; done
    "$tables" -w -F "$chain"
    "$tables" -w -X "$chain"
  done
}

limit_to_tailnet() {
  iptables -w -N "$chain" &&
    iptables -w -A "$chain" ! -i tun+ -j DROP &&
    iptables -w -A "$chain" ! -s 100.64.0.0/10 -j DROP &&
    iptables -w -A "$chain" ! -d "$1" -j DROP &&
    iptables -w -I INPUT 1 -p tcp --dport "$port" -j "$chain" &&
    ip6tables -w -N "$chain" &&
    ip6tables -w -A "$chain" -j DROP &&
    ip6tables -w -I INPUT 1 -p tcp --dport "$port" -j "$chain"
}

close_port() {
  result=still-open
  setprop service.adb.tcp.port 0 || return 1
  if is_listening; then
    setprop ctl.restart adbd
    wait_until 15 is_silent || return 1
  fi
  remove_limit
  result=done
}

open_port() {
  result=no-tailnet
  is_tailnet_address "$1" || return 1
  result=unprotected
  has_value ro.adb.secure 1 || return 1
  result=debugging-off
  has_value init.svc.adbd running || return 1
  close_port || return 1
  if ! limit_to_tailnet "$1"; then
    remove_limit
    result=not-limited
    return 1
  fi
  setprop service.adb.tcp.port "$port"
  setprop ctl.restart adbd
  if ! wait_until 15 is_listening; then
    close_port && result=not-listening
    return 1
  fi
  if [ -f "$kept/address" ]; then echo "$1" >"$kept/address"; fi
  result=done
}

is_active() {
  [ -f "$adb/modules/$1/module.prop" ] &&
    [ ! -e "$adb/modules/$1/remove" ] && [ ! -e "$adb/modules/$1/disable" ]
}

is_kept() {
  [ -f "$kept/address" ] && is_active "$module"
}

forget() {
  rm -rf "$kept" "$adb/modules_update/$module"
  [ ! -d "$adb/modules/$module" ] || touch "$adb/modules/$module/remove"
  if is_kept; then result=failed; else result=done; fi
}

keep() {
  result=no-tailnet
  is_tailnet_address "$1" || return 1
  result=no-magisk
  command -v magisk || return 1
  result=wrong-module
  rm -rf "$kept"
  mkdir "$kept" && cp "$2" "$kept/module.zip" || return 1
  found=$(sha256sum "$kept/module.zip")
  if [ "${found%% *}" != "$3" ]; then
    rm -rf "$kept"
    return 1
  fi
  (umask 022 && magisk --install-module "$kept/module.zip")
  rm -f "$kept/module.zip"
  echo "$1" >"$kept/address"
  if [ -f "$adb/modules_update/$module/service.sh" ] && is_kept; then
    result=done
  else
    forget
    result=not-installed
  fi
}

wait_for_start() {
  wait_until 300 has_value sys.boot_completed 1
  wait_until 60 has_value init.svc.adbd running
}

open_after_restart() {
  [ -f "$kept/address" ] && [ -n "$(pm path "$app")" ] && open_port "$(cat "$kept/address")"
}

run() {
  wait_until 60 take_turn
  case $1 in
  open) open_port "$2" ;;
  close)
    forget
    close_port
    ;;
  keep) keep "$2" "$3" "$4" ;;
  forget) forget ;;
  boot) open_after_restart ;;
  esac
  rm -rf "$turn"
}

report() {
  echo "result=$result"
  if command -v magisk >/dev/null; then echo magisk=yes; fi
  if is_kept; then echo kept=yes; fi
  if is_active wireless-adb; then echo other-module=yes; fi
}

main() {
  umask 077
  trap '' HUP PIPE
  echo started
  [ "$1" != boot ] || wait_for_start
  run "$@" </dev/null >/dev/null 2>&1
  report 2>/dev/null
}

main "$@"
