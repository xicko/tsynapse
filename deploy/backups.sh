reserve=524288
missing=''
replaced=''

forget_unfinished() {
  rm -f "$home"/backups/tsynapse-*.tar.part
}

save() {
  compose up --detach --wait database >&2 || return 1
  if run_once backup --help </dev/null 2>&1 | grep -q -e -keep; then
    run_once backup --keep "$1" </dev/null
  else
    save_file "-$1"
  fi
}

save_file() {
  forget_unfinished
  name=tsynapse-$(date -u +%Y-%m-%dT%H%M%SZ)$1.tar
  mkdir -p "$home/backups"
  if compose up --detach --wait database >&2 && make_room && run_once backup </dev/null >"$home/backups/$name.part"; then
    mv -f "$home/backups/$name.part" "$home/backups/$name"
    echo "$name"
    return
  fi
  forget_unfinished
  return 1
}

make_room() {
  size=$(run_once backup --size </dev/null 2>/dev/null) || return 0
  while true; do
    room=$(free_room)
    lacking=$((size / 1024 + reserve - ${room:-0}))
    if [ -z "$room" ] || [ "$lacking" -le 0 ]; then
      return
    fi
    oldest=$(surplus 2 | tail -n 1)
    if [ -z "$oldest" ]; then
      say "the disk is too full for a backup, $((lacking / 1024 + 1)) MB are missing" >&2
      return 1
    fi
    rm -f "$home/backups/$oldest"
  done
}

free_room() {
  df -Pk "$home/backups" | tail -n 1 | sed 's/.* \([0-9][0-9]*\)  *[0-9]*% .*/\1/'
}

place_of() {
  if [ -f "$home/backups/$1" ]; then
    echo "$home/backups/$1"
  else
    echo "$1"
  fi
}

put_back() {
  if [ -f "$1" ]; then
    run_once restore --replace $missing <"$1"
  else
    run_once restore --replace $missing --kept "$1" </dev/null
  fi
}

is_count() {
  case $1 in
    '' | 0* | *[!0-9]* | ?????*) return 1 ;;
  esac
}

rotate() {
  count=$(value_in "$settings" TSYNAPSE_KEEP_BACKUPS)
  count=${count:-7}
  if ! is_count "$count"; then
    say "no old backup was deleted, because TSYNAPSE_KEEP_BACKUPS=$count in $settings is not a number from 1 to 9999"
    return
  fi
  for name in $(surplus "$count"); do
    rm -f "$home/backups/$name"
  done
}

names_of_backups() {
  (cd "$home/backups" && printf '%s\n' tsynapse-*.tar) | grep '^tsynapse-[0-9TZ-]*[a-z-]*\.tar$' | sort -r
}

surplus() {
  left=$1
  needed=$(value_in "$settings" TSYNAPSE_PREVIOUS_BACKUP)
  for name in $(names_of_backups); do
    if [ "$left" -gt 0 ]; then
      left=$((left - 1))
    elif [ "$name" != "$needed" ] && [ "$name" != "$kept" ]; then
      echo "$name"
    fi
  done
}

restore() {
  chosen=''
  careless=''
  for option in "$@"; do
    case $option in
      --without-backup) careless=yes ;;
      --without-missing) missing=--without-missing ;;
      *) chosen=$(place_of "$option") ;;
    esac
  done
  if [ -z "$chosen" ] || { [ ! -f "$chosen" ] && ! run_once backups </dev/null 2>/dev/null | grep -qF -e "$chosen "; }; then
    fail "${chosen:+there is no backup $chosen. }Name a file or a backup from this list: $home/hub.sh backups"
  fi
  recovery=start_again
  compose stop hub
  if [ -z "$careless" ]; then
    kept=$(save before-restore) || fail "the present data was not saved, so nothing was changed. To lose it, run: $home/hub.sh restore $chosen --without-backup"
    say "the present data is saved in $(place_of "$kept")"
  fi
  compose up --detach --wait database
  put_back "$chosen" || fail 'the backup was not restored'
  start || fail "the hub does not start with the restored data. See why with: $home/hub.sh logs${kept:+. To go back to the data from before, run: $home/hub.sh restore $(place_of "$kept") --without-backup}"
  rotate
}

list_backups() {
  say "saved by the hub itself:"
  run_once backups </dev/null || true
  say "in $home/backups:"
  names_of_backups || true
}

make_backup() {
  kept=$(save_file '') || fail 'the backup failed'
  rotate
  say "saved in $home/backups/$kept"
}

keep() {
  is_count "${1:-}" || fail 'name how many backups to keep, from 1 to 9999: hub.sh keep 30'
  put_in "$settings" TSYNAPSE_KEEP_BACKUPS "$1"
  say "backups to keep from the next one on: $1"
}

read_log() {
  keep_log
  present=$(compose ps --all --quiet hub 2>/dev/null) || present=''
  if [ -n "$present" ] && mkdir -p "$home/logs" 2>/dev/null; then
    replaced=$present
    compose logs --no-log-prefix --tail 100000 hub 2>/dev/null | gzip >"$home/logs/hub.part" || true
  fi
}

keep_log() {
  if [ -n "$replaced" ] && [ "$(compose ps --all --quiet hub 2>/dev/null)" != "$replaced" ]; then
    mv -f "$home/logs/hub.part" "$home/logs/hub-$(date -u +%Y-%m-%dT%H%M%SZ).log.gz" || true
    for log in $(names_of_logs | tail -n +3); do
      rm -f "$home/logs/$log"
    done
  fi
  replaced=''
  rm -f "$home/logs/hub.part" 2>/dev/null || true
}

names_of_logs() {
  for log in "$home"/logs/hub-*.log.gz; do
    [ ! -f "$log" ] || basename "$log"
  done | LC_ALL=C sort -r
}
