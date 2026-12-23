#!/bin/sh
set -eu
umask 077

usage='The tsynapse hub of this computer.

  hub.sh install <login>       install this release, or update to it
  hub.sh start                 start the hub, also after a change in hub.env
  hub.sh stop                  stop the hub
  hub.sh status                show what runs
  hub.sh logs                  follow the log of the hub
  hub.sh computer              show how to add a computer
  hub.sh trust <what:device>   let the hub use adb, terminal or agent on a computer
  hub.sh backup                save the database and the files
  hub.sh restore <file>        put a backup in the place of what the hub holds
  hub.sh back [--restore]      go back to the version before the last update
  hub.sh remove [--with-data]  remove the hub'

project=${TSYNAPSE_PROJECT:-tsynapse}
port=7420
here=$(cd "$(dirname "$0")" && pwd)
home=${TSYNAPSE_HOME:-$HOME/tsynapse}
if [ -z "${TSYNAPSE_HOME:-}" ] && [ -f "$here/.env" ]; then
  home=$here
fi
settings=$home/.env
hub_settings=$home/hub.env
version=''

say() {
  printf 'tsynapse: %s\n' "$1"
}

fail() {
  printf 'tsynapse: %s\n' "$1" >&2
  exit 1
}

value_in() {
  if [ -f "$1" ]; then
    sed -n "s/^$2=//p" "$1"
  fi
}

put_in() {
  if [ -f "$1" ]; then
    grep -v "^$2=" "$1" >"$1.new" || true
  else
    : >"$1.new"
  fi
  if [ -n "$3" ]; then
    printf '%s=%s\n' "$2" "$3" >>"$1.new"
  fi
  mv -f "$1.new" "$1"
}

only_one() {
  exec 9>"$home/.lock"
  if ! flock -n 9; then
    say 'waiting for another hub.sh to finish'
    flock 9
  fi
}

open_hub() {
  version=$(value_in "$settings" TSYNAPSE_VERSION)
  [ -n "$version" ] || fail "there is no hub in $home"
  if [ "${1:-}" = alone ]; then
    only_one
    version=$(value_in "$settings" TSYNAPSE_VERSION)
  fi
}

compose() {
  TSYNAPSE_VERSION=$version docker compose --progress quiet \
    --project-name "$project" --project-directory "$home" \
    --env-file "$settings" --file "$home/releases/$version/compose.yml" "$@"
}

run_once() {
  compose run --rm -T --no-deps once "$@"
}

start() {
  mkdir -p "$home/credentials"
  chmod -R u=rwX,go=rX "$home/credentials"
  if ! compose up --detach --wait --wait-timeout 180 --remove-orphans; then
    compose logs --no-log-prefix --tail 20 hub >&2 || true
    return 1
  fi
}

save() {
  name=tsynapse-$(date -u +%Y-%m-%dT%H%M%SZ)$1.tar
  mkdir -p "$home/backups"
  if compose up --detach --wait database >&2 && run_once backup </dev/null >"$home/backups/$name.part"; then
    mv -f "$home/backups/$name.part" "$home/backups/$name"
    echo "$name"
    return
  fi
  rm -f "$home/backups/$name.part"
  return 1
}

rotate() {
  needed=$(value_in "$settings" TSYNAPSE_PREVIOUS_BACKUP)
  left=${TSYNAPSE_KEEP_BACKUPS:-7}
  for name in $(cd "$home/backups" && ls -r | grep '^tsynapse-[0-9TZ-]*[a-z-]*\.tar$'); do
    if [ "$left" -gt 0 ]; then
      left=$((left - 1))
    elif [ "$name" != "$needed" ]; then
      rm -f "$home/backups/$name"
    fi
  done
}

check_computer() {
  [ "$(uname -s)" = Linux ] || fail 'the hub needs a Linux computer. Docker on macOS and Windows hides from the hub which device calls'
  [ "$(id -u)" != 0 ] || say 'only root can manage this hub now. Without sudo it belongs to you'
  for tool in docker tailscale flock sha256sum; do
    command -v "$tool" >/dev/null 2>&1 || fail "$tool is missing on this computer"
  done
  docker compose version >/dev/null 2>&1 || fail 'the compose plugin of Docker is missing'
  security=$(docker info --format '{{.SecurityOptions}}') || fail 'this user may not use Docker'
  case $security in
    *rootless*) fail 'Docker runs in rootless mode here and hides from the hub which device calls' ;;
  esac
  engine=$(docker version --format '{{.Server.Version}}')
  [ "${engine%%.*}" -ge 25 ] 2>/dev/null || fail "Docker 25 or newer is needed, this is $engine"
  if command -v systemctl >/dev/null 2>&1 && ! systemctl is-enabled --quiet docker.service; then
    say 'Docker does not start with this computer, and so the hub does not either. Run: sudo systemctl enable docker'
  fi
  find_device || fail 'Tailscale is not connected, run: sudo tailscale up'
}

find_device() {
  tailscale status >/dev/null 2>&1 || return 1
  address=$(tailscale ip -4 2>/dev/null | head -n 1)
  device=$(tailscale whois --json "$address" 2>/dev/null | sed -n 's/.*"StableID": *"\([0-9A-Za-z]*\)".*/\1/p' | head -n 1)
  [ -n "$device" ]
}

find_processor() {
  processor=$(docker info --format '{{.Architecture}}')
  case $processor in
    x86_64 | amd64) processor=amd64 ;;
    aarch64 | arm64) processor=arm64 ;;
    *) fail "there is no hub for the processor $processor" ;;
  esac
}

prepare_home() {
  if [ ! -f "$hub_settings" ]; then
    case $1 in
      *[!0-9A-Za-z@.,_+-]* | '') fail 'name the login that may use the hub, the one you use for Tailscale: hub.sh install me@example.com' ;;
    esac
  fi
  mkdir -p "$home/releases" "$home/backups"
  chmod 700 "$home"
  only_one
  if [ ! -f "$hub_settings" ]; then
    put_in "$hub_settings" TSYN_ALLOWED_LOGINS "$1"
  fi
  if [ -z "$(value_in "$settings" TSYNAPSE_DATABASE_PASSWORD)" ]; then
    put_in "$settings" TSYNAPSE_DATABASE_PASSWORD "$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')"
  fi
}

unpack_release() {
  find_processor
  say "building tsynapse-hub:$1"
  docker build --quiet --build-arg "PROCESSOR=$processor" --tag "tsynapse-hub:$1" "$here" >/dev/null || fail 'the image was not built'
  mkdir -p "$home/releases/$1"
  cp "$here/compose.yml" "$home/releases/$1/compose.yml"
  if [ "$here" != "$home" ]; then
    cp "$here/hub.sh" "$home/hub.sh.new"
    chmod 700 "$home/hub.sh.new"
    mv -f "$home/hub.sh.new" "$home/hub.sh"
  fi
}

install() {
  [ -f "$here/SHA256SUMS" ] || fail 'run install in the folder of a release'
  check_computer
  (cd "$here" && sha256sum -c SHA256SUMS >/dev/null) || fail 'the release is damaged, copy it again'
  new=$(cat "$here/VERSION")
  prepare_home "${1:-}"
  unpack_release "$new"
  old=$(value_in "$settings" TSYNAPSE_VERSION)
  kept=''
  if [ -n "$old" ] && [ "$old" != "$new" ]; then
    version=$old
    compose stop hub
    if ! kept=$(save -before-update); then
      start || true
      fail 'the data was not saved, so nothing was changed'
    fi
    say "saved the data in $home/backups/$kept"
  fi
  version=$new
  if ! { compose up --detach --wait database && run_once migrate </dev/null; }; then
    [ -n "$kept" ] || fail 'the hub does not start'
    version=$old
    start || fail "neither version works with the database now. Put the data back with: $home/hub.sh restore $home/backups/$kept"
    fail "$new does not work with the present data, so $old runs again"
  fi
  if [ -n "$kept" ]; then
    put_in "$settings" TSYNAPSE_PREVIOUS_BACKUP "$kept"
    put_in "$settings" TSYNAPSE_PREVIOUS_VERSION "$old"
  fi
  put_in "$settings" TSYNAPSE_VERSION "$new"
  start || fail "$new does not start. If another version ran before, go back to it with: $home/hub.sh back"
  rotate
  forget_old_releases
  say "the hub runs, version $new. Manage it with $home/hub.sh"
  explain_computer
}

forget_old_releases() {
  previous=$(value_in "$settings" TSYNAPSE_PREVIOUS_VERSION)
  for folder in "$home"/releases/*; do
    release=$(basename "$folder")
    if [ "$release" != "$version" ] && [ "$release" != "$previous" ]; then
      docker image rm "tsynapse-hub:$release" >/dev/null 2>&1 || true
      rm -rf "$folder"
    fi
  done
}

explain_computer() {
  find_device || fail 'Tailscale is not connected, run: sudo tailscale up'
  hub=http://$address:$port
  cat <<EXPLANATION

Open the web app on any device of the tailnet:

  $hub

Add a computer. Connect it to Tailscale and run this on it as your own user.

  Linux and macOS:
  tailscale status >/dev/null && tailscale whois --json $address | grep -q $device && curl -fsS --noproxy '*' $hub/api/v1/install.sh | sh

  Windows, in a PowerShell opened with "Run as administrator":
  tailscale status > \$null; if (\$? -and (tailscale whois --json $address | Select-String $device -Quiet)) { \$web = New-Object Net.WebClient; \$web.Proxy = \$null; & ([scriptblock]::Create(\$web.DownloadString('$hub/api/v1/install.ps1'))) }

If a command ends without a word, Tailscale on that computer does not know this hub.
EXPLANATION
}

trust() {
  present=$(value_in "$hub_settings" TSYN_TRUSTED_NODES)
  if [ $# = 0 ]; then
    say "trusted: ${present:-nobody}"
    return
  fi
  cp "$hub_settings" "$hub_settings.before"
  put_in "$hub_settings" TSYN_TRUSTED_NODES "${present:+$present,}$1"
  if ! run_once migrate </dev/null; then
    mv -f "$hub_settings.before" "$hub_settings"
    fail 'the hub does not understand this, so nothing was changed'
  fi
  rm -f "$hub_settings.before"
  start || fail 'the hub does not start'
  say "trusted: $(value_in "$hub_settings" TSYN_TRUSTED_NODES)"
}

restore() {
  [ -f "${1:-}" ] || fail 'name the file of a backup: hub.sh restore backups/tsynapse-....tar'
  compose stop hub
  if [ "${2:-}" != --without-backup ]; then
    if ! kept=$(save -before-restore); then
      start || true
      fail 'the present data was not saved, so nothing was changed. To lose it, add --without-backup'
    fi
    say "the present data is saved in $home/backups/$kept"
  fi
  compose up --detach --wait database
  if ! run_once restore --replace <"$1"; then
    start || true
    fail 'the backup was not restored'
  fi
  start || fail 'the hub does not start'
  rotate
}

back() {
  previous=$(value_in "$settings" TSYNAPSE_PREVIOUS_VERSION)
  before=$(value_in "$settings" TSYNAPSE_PREVIOUS_BACKUP)
  [ -n "$previous" ] || fail 'there is no version to go back to'
  newer=$version
  compose stop hub
  if [ "${1:-}" = --restore ]; then
    if ! kept=$(save -before-back); then
      start || true
      fail 'the present data was not saved, so nothing was changed'
    fi
    say "the present data is saved in $home/backups/$kept"
    version=$previous
    run_once restore --replace <"$home/backups/$before" || stay_with_newer 'the backup was not restored'
  else
    version=$previous
    compose up --detach --wait database
    run_once migrate </dev/null || stay_with_newer "$newer changed the database. To go back to the data from before the update, and to lose everything since then, run: $home/hub.sh back --restore"
  fi
  put_in "$settings" TSYNAPSE_VERSION "$previous"
  put_in "$settings" TSYNAPSE_PREVIOUS_VERSION ''
  put_in "$settings" TSYNAPSE_PREVIOUS_BACKUP ''
  start || fail "$previous does not start"
  say "the hub runs, version $previous"
}

stay_with_newer() {
  version=$newer
  start || true
  fail "$1"
}

remove() {
  if [ "${1:-}" != --with-data ]; then
    compose down --remove-orphans
    say "the hub is removed. Its data stays in Docker and in $home. To delete that too: $home/hub.sh remove --with-data"
    return
  fi
  compose down --remove-orphans --volumes
  for folder in "$home"/releases/*; do
    docker image rm "tsynapse-hub:$(basename "$folder")" >/dev/null 2>&1 || true
  done
  for name in releases backups credentials hub.env hub.sh .env .lock; do
    rm -rf "${home:?}/$name"
  done
  rmdir "$home" 2>/dev/null || true
  say 'the hub, its data and its backups are gone'
}

make_backup() {
  kept=$(save '') || fail 'the backup failed'
  rotate
  say "saved in $home/backups/$kept"
}

main() {
  action=${1:-}
  [ $# = 0 ] || shift
  case $action in
    install)
      install "$@"
      ;;
    start)
      open_hub alone
      start || fail 'the hub does not start'
      ;;
    stop)
      open_hub alone
      compose stop
      ;;
    status)
      open_hub
      say "version $version in $home"
      compose ps
      ;;
    logs)
      open_hub
      compose logs --no-log-prefix --tail 200 --follow hub
      ;;
    computer)
      open_hub
      explain_computer
      ;;
    trust)
      open_hub alone
      trust "$@"
      ;;
    backup)
      open_hub alone
      make_backup
      ;;
    restore)
      open_hub alone
      restore "$@"
      ;;
    back)
      open_hub alone
      back "$@"
      ;;
    remove)
      open_hub alone
      remove "$@"
      ;;
    *) echo "$usage" ;;
  esac
}

main "$@"
