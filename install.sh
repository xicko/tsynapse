#!/bin/sh
set -eu
mask=$(umask)
umask 077

version=''
built=''
signers=''
makers=''
downloads=${TSYNAPSE_DOWNLOADS:-https://github.com/xicko/tsynapse/releases/download}
command='curl -fsSL https://github.com/xicko/tsynapse/releases/latest/download/install.sh | sh'
home=$HOME/tsynapse
hub=''
login=''
as_hub=''
folder=''

say() {
  printf 'tsynapse: %s\n' "$1"
}

fail() {
  printf 'tsynapse: %s\n' "$1" >&2
  exit 1
}

has_terminal() {
  (: </dev/tty) 2>/dev/null
}

ask() {
  has_terminal || return 1
  printf 'tsynapse: %s [y/N] ' "$1" >/dev/tty
  read -r answer </dev/tty || return 1
  case $answer in
    [yY]*) ;;
    *) return 1 ;;
  esac
}

as_root() {
  reason=$1
  shift
  say "$reason. This needs root: sudo $*"
  ask 'Run this now?' || fail 'run that line yourself, and then this command again'
  sudo "$@" </dev/tty || fail 'that did not work, so nothing else was done'
}

find_system() {
  processor=$(uname -m)
  case $(uname -s) in
    Linux) system=linux ;;
    Darwin)
      system=darwin
      PATH="$PATH:/Applications/Tailscale.app/Contents/MacOS"
      if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then
        processor=arm64
      fi
      ;;
    *) fail "there is no tsynapse for $(uname -s) in this script. For Windows the hub shows a command under Devices > Add a computer" ;;
  esac
  case $processor in
    x86_64 | amd64) processor=amd64 ;;
    aarch64 | arm64) processor=arm64 ;;
    *) fail "there is no tsynapse for the processor $processor" ;;
  esac
  program=tsyn-$system-$processor
  if [ "$system" = darwin ]; then
    release=$(sw_vers -productVersion | cut -d . -f 1)
    [ "$release" -ge 12 ] || fail "macOS 12 or newer is needed, this is macOS $release"
    [ "$release" -ge 13 ] || program=$program-macos12
  fi
}

check_tools() {
  for tool in curl gzip tar; do
    command -v "$tool" >/dev/null 2>&1 || fail "$tool is missing on this computer. Install it and run this command again"
  done
  if has_ssh_keygen; then
    checker=is_signed_for_ssh
  elif has_openssl; then
    checker=is_signed_for_openssl
  else
    fail 'nothing here can check the signature of a release. Install OpenSSH 8.1 or OpenSSL 3, or a newer one, and run this command again'
  fi
}

has_ssh_keygen() {
  case $(LC_ALL=C ssh-keygen -Y 2>&1 || true) in
    *'requires an argument'*) ;;
    *) return 1 ;;
  esac
}

has_openssl() {
  openssl pkeyutl -help 2>&1 | grep -q -e '-rawin'
}

is_signed_for_ssh() {
  printf '%s\n' "$signers" | sed 's/^/tsynapse /' >"$folder/signers"
  ssh-keygen -Y verify -f "$folder/signers" -I tsynapse -n tsynapse-release \
    -s "$folder/SHA256SUMS.sig" <"$folder/SHA256SUMS"
}

is_signed_for_openssl() {
  {
    printf 'SSHSIG\000\000\000\020tsynapse-release\000\000\000\000\000\000\000\006sha512\000\000\000\100'
    openssl dgst -sha512 -binary <"$folder/SHA256SUMS"
  } >"$folder/signed"
  sed '/^-/d' "$folder/SHA256SUMS.sig" | openssl base64 -d | tail -c 64 >"$folder/signature"
  for maker in $makers; do
    printf '%s\n' '-----BEGIN PUBLIC KEY-----' "MCowBQYDK2VwAyEA$maker" '-----END PUBLIC KEY-----' >"$folder/maker.pem"
    if openssl pkeyutl -verify -pubin -inkey "$folder/maker.pem" -rawin -in "$folder/signed" -sigfile "$folder/signature"; then
      return
    fi
  done
  return 1
}

check_tailscale() {
  command -v tailscale >/dev/null 2>&1 || fail 'Tailscale is missing on this computer. Install it from https://tailscale.com/download, log in with the account of your other devices, and run this command again'
  if tailscale status >/dev/null 2>&1; then
    return
  fi
  if [ "$system" = darwin ]; then
    fail 'Tailscale is not connected. Open it, log in, and run this command again'
  fi
  as_root 'Tailscale is not connected' tailscale up
  tailscale status >/dev/null 2>&1 || fail 'Tailscale is still not connected'
}

checksum_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum <"$1" | cut -d ' ' -f 1
  else
    shasum -a 256 <"$1" | cut -d ' ' -f 1
  fi
}

fetch() {
  curl --fail --silent --show-error --location --proto-redir '=https' --retry 3 \
    --output "$folder/$1" "$downloads/v$version/$1" ||
    fail "$1 did not arrive whole, so nothing of it was run. Run this command again"
}

check_release() {
  fetch SHA256SUMS
  fetch SHA256SUMS.sig
  $checker >/dev/null 2>&1 ||
    fail 'the list of this release is not signed by its maker, so nothing was run'
  [ -n "$(expected "tsynapse-$version.tar.gz")" ] || fail 'this list belongs to another release, so nothing was run'
}

expected() {
  sed -n "s/^\([0-9a-f]\{64\}\)  $1\$/\1/p" "$folder/SHA256SUMS"
}

fetch_checked() {
  wanted=$(expected "$1")
  [ -n "$wanted" ] || fail "this release has no $1"
  say "downloading $1"
  fetch "$1"
  [ "$(checksum_of "$folder/$1")" = "$wanted" ] || fail "$1 is damaged or was changed, so nothing of it was run"
}

look_for_hubs() {
  for pause in 1 2 4 0; do
    if "$folder/$program" find-hub --plain >"$folder/hubs" 2>"$folder/problem" && [ -s "$folder/hubs" ]; then
      return
    fi
    sleep "$pause"
  done
  [ ! -s "$folder/problem" ] || fail "your tailnet could not be asked for a hub: $(cat "$folder/problem")"
}

find_hub() {
  fetch_checked "$program.gz"
  gzip -d "$folder/$program.gz"
  chmod 700 "$folder/$program"
  say 'looking for your hub on the tailnet'
  look_for_hubs
  if [ -n "$hub" ]; then
    cut -d ' ' -f 1 <"$folder/hubs" | grep -qxF -e "${hub%/}" || fail "no hub of your tailnet answers at $hub"
    hub=${hub%/}
    return
  fi
  case $(wc -l <"$folder/hubs" | tr -d ' ') in
    0) ;;
    1)
      read -r hub name <"$folder/hubs"
      say "found your hub on $name, at $hub"
      ;;
    *)
      say 'there are several hubs on your tailnet:'
      cat "$folder/hubs"
      fail "name one of them: $command -s -- --hub http://…"
      ;;
  esac
}

add_computer() {
  curl --fail --silent --show-error --noproxy '*' --output "$folder/add.sh" "$hub/api/v1/install.sh" ||
    fail "the hub at $hub did not hand out its script"
  (
    umask "$mask"
    exec sh "$folder/add.sh" "$@"
  )
}

hub_here() {
  [ ! -f "$home/.env" ] || sed -n 's/^TSYNAPSE_VERSION=//p' "$home/.env"
}

is_from_here() {
  maker=$(sed -n 's/^ *"publicKey": *"\([^"]*\)".*/\1/p' "$list" 2>/dev/null)
  case " $makers " in
    *" ${maker:-none} "*) ;;
    *) return 1 ;;
  esac
}

prepare_docker() {
  command -v docker >/dev/null 2>&1 || fail 'the hub runs in Docker, which is missing here. Install it as in https://docs.docker.com/engine/install/ and run this command again'
  if command -v systemctl >/dev/null 2>&1 && ! systemctl is-active --quiet docker; then
    as_root 'Docker does not run. It will start now, and whenever this computer starts' systemctl enable --now docker
  fi
  in_group=''
  if ! docker info >/dev/null 2>&1; then
    user=$(id -un)
    if ! id -nG "$user" | tr ' ' '\n' | grep -qx docker; then
      as_root "your account $user may not use Docker yet. Whoever may can do everything on this computer" usermod -aG docker "$user"
    fi
    in_group=yes
  fi
  prepare_compose
}

prepare_compose() {
  ! docker compose version >/dev/null 2>&1 || return 0
  for package in docker-compose-plugin docker-compose-v2; do
    if apt-cache show "$package" >/dev/null 2>&1; then
      as_root 'Docker has no Compose here, which starts the hub' apt-get install --yes "$package"
      break
    fi
  done
  docker compose version >/dev/null 2>&1 ||
    fail 'the hub needs Docker Compose, which is missing here. Install it as in https://docs.docker.com/compose/install/linux/ and run this command again'
}

run_hub_script() {
  script=$folder/tsynapse-$version/hub.sh
  if [ -z "$in_group" ]; then
    "$script" install ${login:+"$login"} </dev/null
    return
  fi
  command -v sg >/dev/null 2>&1 || fail 'your account may use Docker after you log in again. Do that, and run this command again'
  TSYNAPSE_SCRIPT=$script TSYNAPSE_LOGIN=$login sg docker -c '"$TSYNAPSE_SCRIPT" install ${TSYNAPSE_LOGIN:+"$TSYNAPSE_LOGIN"}' </dev/null
}

install_hub() {
  prepare_docker
  fetch_checked "tsynapse-$version.tar.gz"
  tar -xzf "$folder/tsynapse-$version.tar.gz" -C "$folder"
  run_hub_script || fail "the hub was not installed. If it asks for a login, name it: $command -s -- --as-hub --login me@example.com"
  [ -z "$in_group" ] || say "log in again before you use $home/hub.sh"
  say 'on your other computers, run the same command that you ran here'
}

offer_hub() {
  if [ "$system" != linux ]; then
    fail 'there is no hub on your tailnet yet. It needs a Linux computer that is always on. Run this command there first, and then here again'
  fi
  if [ -f "$home/hub.env" ]; then
    fail "the hub on this computer does not run. Start it: $home/hub.sh start"
  fi
  say 'there is no hub on your tailnet yet. It keeps the data of your devices, and runs in Docker on a Linux computer that is always on'
  if [ -z "$as_hub" ] && ! ask 'Shall this computer be the hub?'; then
    fail "nothing was installed. To make this computer the hub without a question: $command -s -- --as-hub"
  fi
  install_hub
}

is_older() {
  time=$(sed -n 's/.*\\"builtAt\\":\([0-9]\{1,15\}\)[,}].*/\1/p' "$list" 2>/dev/null)
  [ -n "$time" ] && [ "$time" -lt "$built" ]
}

needs_update() {
  present=$(hub_here)
  list=$home/releases/$present/programs.json
  [ -n "$present" ] && [ "$present" != "$version" ] && is_from_here || return 1
  is_older || {
    say "the hub on this computer has version $present, which is not older than $version, so it stays"
    return 1
  }
}

offer_update() {
  say "the hub on this computer has version $present, and this is $version"
  if [ -z "$as_hub" ] && ! ask 'Shall it be updated?'; then
    fail "nothing was changed. To update it without a question: $command -s -- --as-hub"
  fi
  install_hub
}

main() {
  [ -n "$version" ] && [ -n "$built" ] && [ -n "$signers" ] || fail "this file is the source of the script. Build a release first, see docs/setup.md"
  while [ $# -gt 0 ]; do
    case $1 in
      --as-hub) as_hub=yes ;;
      --hub | --login)
        [ $# -ge 2 ] || fail "$1 needs a value"
        if [ "$1" = --hub ]; then hub=$2; else login=$2; fi
        shift
        ;;
      *) break ;;
    esac
    shift
  done
  [ "$(id -u)" != 0 ] || fail 'run this as your own user, without sudo. It asks before each step that needs root'
  find_system
  check_tools
  check_tailscale
  folder=$(mktemp -d "$HOME/.tsynapse-install.XXXXXX")
  trap 'rm -rf "$folder"' EXIT
  trap 'exit 1' HUP INT TERM
  check_release
  if needs_update; then
    offer_update
    return
  fi
  find_hub
  if [ -n "$hub" ]; then
    add_computer "$@"
  else
    offer_hub
  fi
}

main "$@"
