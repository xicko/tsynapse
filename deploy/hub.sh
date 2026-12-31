#!/bin/sh
set -eu
umask 077

usage='The tsynapse hub of this computer.

  hub.sh install [<login>]     install this release, or update to it. Without a
                               login it belongs to the login that this computer
                               has in Tailscale. In the folder of an app for
                               Macs, add that app
  hub.sh start                 start the hub, also after a change in hub.env
  hub.sh stop                  stop the hub
  hub.sh status                show what runs, how the hub is doing and how much
                               disk space it takes
  hub.sh logs                  follow the log of the hub
  hub.sh computer              show how to add a computer
  hub.sh trust <what:device>   let the hub use adb, terminal or agent on a computer,
                               let that computer keep copies: backup:<device>,
                               or sync folders with others: folders:<device>
  hub.sh backup                save the database and the files in one file that
                               can go to another computer. The hub also saves
                               its data by itself, see Settings in the app
  hub.sh keep <number>         keep this many of these files, 7 at first
  hub.sh backups               list both kinds of backups
  hub.sh restore <backup>      put a backup in the place of what the hub holds,
                               and save that first. --without-backup loses it,
                               --without-missing leaves out damaged files
  hub.sh back [--restore]      go back to the version before the last update
  hub.sh remove [--with-data]  remove the hub. --with-data deletes its data and
                               backups too, once you typed the name of this
                               computer'

project=tsynapse
port=7420
here=$(cd "$(dirname "$0")" && pwd)
home=${TSYNAPSE_HOME:-$HOME/tsynapse}
if [ -z "${TSYNAPSE_HOME:-}" ] && [ -f "$here/.env" ]; then
  home=$here
fi
settings=$home/.env
hub_settings=$home/hub.env
functions=$here
[ -f "$functions/macos.sh" ] || functions=$home
. "$functions/backups.sh"
. "$functions/image.sh"
. "$functions/macos.sh"
version=''
kept=''
locked=''
recovery=''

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

finish() {
  status=$?
  trap '' HUP INT PIPE TERM
  set +e
  if [ -n "$recovery" ] && [ "$status" -gt 128 ]; then
    say 'interrupted, wait a moment' 2>/dev/null || exec >/dev/null 2>&1
  fi
  [ -z "$locked" ] || forget_unfinished
  $recovery
  exit "$status"
}

only_one() {
  exec 9>"$home/.lock"
  if ! flock -n 9; then
    say 'waiting for another hub.sh to finish'
    flock 9
  fi
  locked=yes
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
  mkdir -p "$home/credentials" "$home/macos"
  chmod -R u=rwX,go=rX "$home/credentials" "$home/macos"
  read_log
  if compose up --detach --wait --wait-timeout 180 --remove-orphans; then
    recovery=''
    keep_log
    return
  fi
  keep_log
  recovery=''
  compose logs --no-log-prefix --tail 20 hub >&2 || true
  return 1
}

start_again() {
  if start; then
    say "version $version runs again"
  else
    say "the hub does not start. See why with: $home/hub.sh logs"
  fi
}

check_computer() {
  [ "$(uname -s)" = Linux ] || fail 'the hub needs a Linux computer. Docker on macOS and Windows hides from the hub which device calls'
  [ "$(id -u)" != 0 ] || say 'only root can manage this hub now. Without sudo it belongs to you'
  command -v docker >/dev/null 2>&1 || fail 'the hub runs in Docker, which is missing here. Install it as in https://docs.docker.com/engine/install/ and try again'
  command -v tailscale >/dev/null 2>&1 || fail 'Tailscale is missing on this computer. Install it from https://tailscale.com/download, log in, and try again'
  for tool in flock sha256sum; do
    command -v "$tool" >/dev/null 2>&1 || fail "$tool is missing on this computer"
  done
  docker compose version >/dev/null 2>&1 || fail 'the hub needs Docker Compose, which is missing here. Install it as in https://docs.docker.com/compose/install/linux/ and try again. On Ubuntu this is enough: sudo apt-get install docker-compose-v2'
  if ! security=$(LC_ALL=C docker info --format '{{.SecurityOptions}}' 2>&1); then
    case $security in
      *'permission denied'*) fail "your account $(id -un) may not use Docker yet. Run this, log in again and try again: sudo usermod -aG docker $(id -un)" ;;
      *) fail "Docker does not run. Start it and try again: sudo systemctl enable --now docker" ;;
    esac
  fi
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
  who=$(tailscale whois --json "$address" 2>/dev/null || true)
  device=$(printf '%s\n' "$who" | sed -n 's/.*"StableID": *"\([0-9A-Za-z]*\)".*/\1/p' | head -n 1)
  owner=$(printf '%s\n' "$who" | sed -n 's/.*"LoginName": *"\([^"]*\)".*/\1/p' | head -n 1)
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
  if [ -e "$home/.git" ] && [ -z "$(value_in "$settings" TSYNAPSE_DATABASE_PASSWORD)" ]; then
    fail "the source code is in $home, where the hub wants to live. Give the source another name, then install again: mv $home $home-source"
  fi
  logins=$1
  if [ -z "$logins" ] && [ "$owner" != tagged-devices ]; then
    logins=$owner
  fi
  if [ ! -f "$hub_settings" ]; then
    case $logins in
      *[!0-9A-Za-z@.,_+-]* | '') fail 'name the login that may use the hub, the one you use for Tailscale: hub.sh install me@example.com' ;;
    esac
  fi
  mkdir -p "$home/releases" "$home/backups" "$home/credentials" "$home/macos"
  chmod 700 "$home"
  only_one
  if [ ! -f "$hub_settings" ]; then
    put_in "$hub_settings" TSYN_ALLOWED_LOGINS "$logins"
    say "the hub belongs to $logins. To let others in, change TSYN_ALLOWED_LOGINS in $hub_settings"
  fi
  if [ -z "$(value_in "$settings" TSYNAPSE_DATABASE_PASSWORD)" ]; then
    put_in "$settings" TSYNAPSE_DATABASE_PASSWORD "$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')"
  fi
}

unpack_release() {
  find_processor
  say "building tsynapse-hub:$1"
  make_image "$1" || fail 'the image was not built'
  mkdir -p "$home/releases/$1"
  cp "$here/compose.yml" "$home/releases/$1/compose.yml"
  cp "$here/programs/programs.json" "$home/releases/$1/programs.json"
  if [ "$here" != "$home" ]; then
    for part in backups.sh image.sh macos.sh; do
      cp "$here/$part" "$home/$part.new"
      mv -f "$home/$part.new" "$home/$part"
    done
    cp "$here/hub.sh" "$home/hub.sh.new"
    chmod 700 "$home/hub.sh.new"
    mv -f "$home/hub.sh.new" "$home/hub.sh"
  fi
}

install() {
  [ -f "$here/SHA256SUMS" ] || fail 'run install in the folder of a release'
  (cd "$here" && sha256sum -c SHA256SUMS >/dev/null) || fail 'the release is damaged, copy it again'
  if [ ! -f "$here/compose.yml" ]; then
    add_mac_app
    return
  fi
  check_computer
  new=$(cat "$here/VERSION")
  prepare_home "${1:-}"
  old=$(value_in "$settings" TSYNAPSE_VERSION)
  [ -z "$old" ] || keep_postgres "$home/releases/$old" "$here" "$new"
  unpack_release "$new"
  if [ -n "$old" ] && [ "$old" != "$new" ]; then
    keep_mac_app "$old"
    version=$old
    recovery=start_again
    compose stop hub
    kept=$(save before-update) || fail 'the data was not saved, so nothing was changed'
    say "saved the data in $(place_of "$kept")"
    recovery=undo_update
  fi
  version=$new
  if ! { compose up --detach --wait database && run_once migrate </dev/null; }; then
    [ -n "$kept" ] || fail 'the hub does not start'
    fail "$new does not work with the present data, so nothing was changed"
  fi
  if [ -n "$kept" ]; then
    put_in "$settings" TSYNAPSE_PREVIOUS_BACKUP "$kept"
    put_in "$settings" TSYNAPSE_PREVIOUS_VERSION "$old"
  fi
  put_in "$settings" TSYNAPSE_VERSION "$new"
  [ -z "$old" ] || recovery=start_again
  start || fail "$new does not start. If another version ran before, go back to it with: $home/hub.sh back"
  rotate
  forget_old_releases
  say "the hub runs, version $new. Manage it with $home/hub.sh"
  if crontab -l 2>/dev/null | grep -q 'hub\.sh backup'; then
    say 'the hub saves its data every night by itself now. The line with "hub.sh backup" in crontab -e still writes complete files, so remove it if you do not copy them elsewhere'
  fi
  explain_computer
}

undo_update() {
  version=$old
  if ! { compose up --detach --wait database && run_once migrate </dev/null; }; then
    say 'the update had already changed the database, so the data from before it is put back'
    if ! put_back "$(place_of "$kept")"; then
      say "that did not work. Try it again with: $home/hub.sh restore $(place_of "$kept") --without-backup"
      return
    fi
  fi
  start_again
}

explain_computer() {
  find_device || fail 'Tailscale is not connected, run: sudo tailscale up'
  hub=http://$address:$port
  cat <<EXPLANATION

Open the web app on any device of the tailnet:

  $hub

Add a computer. Connect it to Tailscale and run this on it as your own user.

  Linux and macOS:
  PATH="\$PATH:/Applications/Tailscale.app/Contents/MacOS"; if ! tailscale status >/dev/null; then echo 'tsynapse: Tailscale is not connected here. Log in to it and try again' >&2; elif ! tailscale whois --json $address | grep -q '"StableID": *"$device"'; then echo 'tsynapse: Tailscale here is not logged in to the account of your hub' >&2; elif command -v curl >/dev/null; then curl -fsS --noproxy '*' $hub/api/v1/install.sh; else http_proxy='' wget -qO- $hub/api/v1/install.sh; fi | sh

  Windows, in a PowerShell opened with "Run as administrator":
  tailscale status > \$null; if (-not \$?) { Write-Host 'tsynapse: Tailscale is not connected here. Log in to it and try again' } elseif (-not (tailscale whois --json $address | Select-String '"StableID": *"$device"' -Quiet)) { Write-Host 'tsynapse: Tailscale here is not logged in to the account of your hub' } else { \$web = New-Object Net.WebClient; \$web.Proxy = \$null; & ([scriptblock]::Create(\$web.DownloadString('$hub/api/v1/install.ps1'))) }
EXPLANATION
}

trust() {
  present=$(value_in "$hub_settings" TSYN_TRUSTED_NODES)
  if [ $# = 0 ]; then
    say "trusted: ${present:-nobody}"
    return
  fi
  cp "$hub_settings" "$hub_settings.before"
  recovery=withdraw_trust
  put_in "$hub_settings" TSYN_TRUSTED_NODES "${present:+$present,}$1"
  run_once migrate </dev/null || fail 'the hub does not understand this, so nothing was changed'
  recovery=start_again
  rm -f "$hub_settings.before"
  start || fail 'the hub does not start'
  say "trusted: $(value_in "$hub_settings" TSYN_TRUSTED_NODES)"
}

withdraw_trust() {
  mv -f "$hub_settings.before" "$hub_settings"
}

back() {
  previous=$(value_in "$settings" TSYNAPSE_PREVIOUS_VERSION)
  before=$(value_in "$settings" TSYNAPSE_PREVIOUS_BACKUP)
  [ -n "$previous" ] || fail 'there is no version to go back to'
  keep_postgres "$home/releases/$version" "$home/releases/$previous" "$previous"
  newer=$version
  recovery=stay_with_newer
  compose stop hub
  if [ "${1:-}" = --restore ]; then
    kept=$(save before-back) || fail 'the present data was not saved, so nothing was changed'
    say "the present data is saved in $(place_of "$kept")"
    version=$previous
    put_back "$(place_of "$before")" || fail 'the backup was not restored'
  else
    version=$previous
    compose up --detach --wait database
    run_once migrate </dev/null || fail "$newer changed the database. To go back to the data from before the update, and to lose everything since then, run: $home/hub.sh back --restore"
  fi
  recovery=start_again
  put_in "$settings" TSYNAPSE_VERSION "$previous"
  put_in "$settings" TSYNAPSE_PREVIOUS_VERSION ''
  put_in "$settings" TSYNAPSE_PREVIOUS_BACKUP ''
  start || fail "$previous does not start"
  say "the hub runs, version $previous"
}

stay_with_newer() {
  version=$newer
  start_again
}

agreed_to_lose_data() {
  name=$(uname -n)
  name=${name%%.*}
  typed=${1:-}
  if [ -z "$typed" ] && [ -t 0 ]; then
    say "this deletes the data of the hub on $name and every backup in $home. Nothing brings them back"
    printf 'tsynapse: type %s to delete them: ' "$name"
    read -r typed || true
  fi
  [ "$typed" = "$name" ] || fail "nothing was deleted. Name this computer to delete the data and every backup: $home/hub.sh remove --with-data $name"
}

remove() {
  if [ "${1:-}" != --with-data ]; then
    compose down --remove-orphans
    say "the hub is removed. Its data stays in Docker and in $home, and $home/hub.sh start brings the hub back. To delete the data and the backups too: $home/hub.sh remove --with-data"
    return
  fi
  agreed_to_lose_data "${2:-}"
  postgres=$(database_image "$home/releases/$version")
  compose down --remove-orphans --volumes
  for folder in "$home"/releases/*; do
    docker image rm "tsynapse-hub:$(basename "$folder")" >/dev/null 2>&1 || true
  done
  forget_loose_images
  for name in releases backups logs credentials macos macos.old hub.env hub.sh backups.sh image.sh macos.sh .env .lock; do
    rm -rf "${home:?}/$name"
  done
  rmdir "$home" 2>/dev/null || true
  say 'the hub, its data and its backups are gone. The image of Postgres stays in Docker, because something else may use it. Without that: docker image rm'" $postgres"
  say 'on each computer, tsyn uninstall removes the node'
}

main() {
  action=${1:-}
  [ $# = 0 ] || shift
  trap finish EXIT
  trap 'exit 129' HUP
  trap 'exit 130' INT
  trap 'exit 141' PIPE
  trap 'exit 143' TERM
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
      case $(compose ps --all --format '{{.State}}' hub) in
        '' | created | exited) say "the hub does not run. Start it with: $home/hub.sh start" ;;
        *)
          compose ps
          compose exec -T hub tsyn status || say "the hub does not answer. See why with: $home/hub.sh logs"
          ;;
      esac
      show_room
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
    backups)
      open_hub
      list_backups
      ;;
    keep)
      open_hub alone
      keep "$@"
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
    '' | help | --help | -h) echo "$usage" ;;
    *) fail "there is no command $action. To see all of them, run: $0" ;;
  esac
}

main "$@"
