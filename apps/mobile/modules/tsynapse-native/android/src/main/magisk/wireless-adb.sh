chain=tsynapse_adb
answers=tsynapse_adb_out
adb_uids='(0|2000)'
module=tsynapse-wireless-adb
adb=/data/adb
kept=$adb/tsynapse-wireless-adb
turn=/dev/tsynapse-wireless-adb
port=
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

is_port() {
  case $1 in
    '' | 0* | *[!0-9]* | ??????*) return 1 ;;
  esac
  [ "$1" -le 65535 ]
}

is_tailnet_address() {
  case $1 in
    *[!0-9.]*) return 1 ;;
    100.*.*.*) return 0 ;;
    *) return 1 ;;
  esac
}

chosen_port() {
  chosen=$(getprop service.adb.tcp.port)
  [ -n "$chosen" ] || chosen=$(getprop persist.adb.tcp.port)
  if is_port "$chosen"; then echo "$chosen"; fi
}

is_listening() {
  cat /proc/net/tcp /proc/net/tcp6 |
    grep -qE ":$(printf %04X "$port") [0-9A-F]*:0000 0A [0-9A-F:]* [0-9A-F:]* [0-9A-F]* +$1 "
}

adb_is_listening() {
  is_listening "$adb_uids"
}

adb_is_silent() {
  ! adb_is_listening
}

remove_limit() {
  for tables in iptables ip6tables; do
    while "$tables" -w -t mangle -D PREROUTING -p tcp -j "$chain"; do :; done
    "$tables" -w -t mangle -F "$chain"
    "$tables" -w -t mangle -X "$chain"
  done
  while iptables -w -t filter -D OUTPUT -p tcp -j "$answers"; do :; done
  iptables -w -t filter -F "$answers"
  iptables -w -t filter -X "$answers"
}

let_only_tailnet_in() {
  iptables -w -t mangle -N "$chain" &&
    iptables -w -t mangle -A "$chain" -p tcp ! --dport "$port" -j RETURN &&
    iptables -w -t mangle -A "$chain" ! -s 100.64.0.0/10 -j DROP &&
    iptables -w -t mangle -A "$chain" ! -d "$1" -j DROP &&
    iptables -w -t mangle -A "$chain" -i tun+ -j RETURN &&
    iptables -w -t mangle -A "$chain" -i tailscale+ -j RETURN &&
    iptables -w -t mangle -A "$chain" -j DROP &&
    iptables -w -t mangle -I PREROUTING 1 -p tcp -j "$chain" &&
    ip6tables -w -t mangle -N "$chain" &&
    ip6tables -w -t mangle -A "$chain" -p tcp --dport "$port" -j DROP &&
    ip6tables -w -t mangle -I PREROUTING 1 -p tcp -j "$chain"
}

let_only_adb_answer() {
  iptables -w -t filter -N "$answers" &&
    iptables -w -t filter -A "$answers" -p tcp ! --sport "$port" -j RETURN &&
    iptables -w -t filter -A "$answers" -m owner --uid-owner 2000 -j RETURN &&
    iptables -w -t filter -A "$answers" -m owner --uid-owner 0 -j RETURN &&
    iptables -w -t filter -A "$answers" -j DROP &&
    iptables -w -t filter -I OUTPUT 1 -p tcp -j "$answers"
}

verify() {
  is_port "$1" || return 1
  port=$1
  if adb_is_listening; then
    result='done'
  elif is_listening '[0-9]+'; then
    result='port-taken'
  else
    result=not-listening
  fi
}

close_port() {
  result=still-open
  in_use=$(chosen_port)
  port=${port:-${in_use:-5555}}
  setprop service.adb.tcp.port 0 || return 1
  if has_value init.svc.adbd running && { [ -n "$in_use" ] || adb_is_listening; }; then
    setprop ctl.restart adbd
    if ! wait_until 15 adb_is_silent; then
      setprop service.adb.tcp.port "$port"
      return 1
    fi
  fi
  remove_limit
  result='done'
}

open_port() {
  is_port "$2" || return 1
  result=no-tailnet
  is_tailnet_address "$1" || return 1
  result=unprotected
  has_value ro.adb.secure 1 || return 1
  result=debugging-off
  has_value init.svc.adbd running || return 1
  result=other-port
  in_use=$(chosen_port)
  [ "${in_use:-$2}" = "$2" ] || return 1
  port=$2
  close_port || return 1
  if ! let_only_tailnet_in "$1" || ! let_only_adb_answer; then
    remove_limit
    result=not-limited
    return 1
  fi
  setprop service.adb.tcp.port "$port"
  setprop ctl.restart adbd
  if ! wait_until 15 adb_is_listening; then
    close_port && verify "$2"
    return 1
  fi
  if [ -f "$kept/address" ]; then remember "$1" "$2"; fi
  result='done'
}

is_active() {
  [ -f "$adb/modules/$1/module.prop" ] &&
    [ ! -e "$adb/modules/$1/remove" ] && [ ! -e "$adb/modules/$1/disable" ]
}

opens_adb() {
  grep -qs 'adb\.tcp\.port' "$1"/*.sh "$1"/*.prop
}

has_other_module() {
  for folder in "$adb"/modules/*; do
    id=${folder##*/}
    if [ "$id" != "$module" ] && is_active "$id" && opens_adb "$folder"; then return 0; fi
  done
  opens_adb "$adb/service.d" || opens_adb "$adb/post-fs-data.d"
}

is_wished() {
  [ -f "$(cat "$kept/wish")" ]
}

is_kept() {
  [ -f "$kept/address" ] && is_wished && is_active "$module"
}

remember() {
  echo "$1" >"$kept/address"
  echo "$2" >"$kept/port"
}

forget() {
  rm -rf "$kept" "$adb/modules_update/$module"
  [ ! -d "$adb/modules/$module" ] || touch "$adb/modules/$module/remove"
  if is_kept; then result=failed; else result='done'; fi
}

keep() {
  is_port "$2" || return 1
  result=no-tailnet
  is_tailnet_address "$1" || return 1
  result=no-magisk
  command -v magisk || return 1
  result=other-module
  ! has_other_module || return 1
  result=wrong-module
  rm -rf "$kept"
  mkdir "$kept" && cp "$3" "$kept/module.zip" || return 1
  found=$(sha256sum "$kept/module.zip")
  if [ "${found%% *}" != "$4" ]; then
    rm -rf "$kept"
    return 1
  fi
  (umask 022 && magisk --install-module "$kept/module.zip")
  rm -f "$kept/module.zip"
  remember "$1" "$2"
  echo "$4" >"$kept/sha256"
  echo "$5" >"$kept/wish"
  if [ -f "$adb/modules_update/$module/service.sh" ] && is_kept; then
    result='done'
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
  [ -f "$kept/address" ] || return 1
  if is_wished; then
    open_port "$(cat "$kept/address")" "$(cat "$kept/port")"
  else
    forget
  fi
}

run() {
  wait_until 60 take_turn
  case $1 in
    look) result='done' ;;
    verify) verify "$2" ;;
    open) open_port "$2" "$3" ;;
    close)
      forget
      close_port
      ;;
    keep) keep "$2" "$3" "$4" "$5" "$6" ;;
    forget) forget ;;
    boot) open_after_restart ;;
  esac
  rm -rf "$turn"
}

report() {
  echo "result=$result"
  in_use=$(chosen_port)
  port=${in_use:-$port}
  if [ -n "$port" ]; then echo "port=$port"; fi
  if command -v magisk >/dev/null; then echo magisk=yes; fi
  if is_kept; then echo "kept=$(cat "$kept/sha256")"; fi
  if has_other_module; then echo other-module=yes; fi
}

main() {
  umask 077
  trap '' HUP PIPE
  (echo started)
  [ "$1" != boot ] || wait_for_start
  run "$@" </dev/null >/dev/null 2>&1
  report 2>/dev/null
}

main "$@"
