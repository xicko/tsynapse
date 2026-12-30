#!/bin/sh
set -eu

applications=/Applications
wants_app=yes

fail() {
  echo "tsynapse: $1" >&2
  exit 1
}

find_system() {
  release=0
  processor=$(uname -m)
  case $(uname -s) in
    Linux) system=linux ;;
    Darwin)
      system=darwin
      release=$(sw_vers -productVersion | cut -d . -f 1)
      if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then
        processor=arm64
      fi
      ;;
    *) fail "there is no tsyn for $(uname -s)" ;;
  esac
  case $processor in
    x86_64 | amd64) processor=amd64 ;;
    aarch64 | arm64) processor=arm64 ;;
    *) fail "there is no tsyn for the processor $processor" ;;
  esac
}

choose_program() {
  chosen=''
  chosen_minimum=-1
  oldest=''
  while read -r name for_system for_processor minimum checksum; do
    if [ "$for_system" != "$system" ] || [ "$for_processor" != "$processor" ]; then
      continue
    fi
    if [ "$minimum" -gt "$release" ]; then
      if [ -z "$oldest" ] || [ "$minimum" -lt "$oldest" ]; then
        oldest=$minimum
      fi
      continue
    fi
    if [ "$minimum" -gt "$chosen_minimum" ]; then
      chosen=$name
      chosen_minimum=$minimum
      expected=$checksum
    fi
  done <<PROGRAMS
$programs
PROGRAMS
  if [ -n "$chosen" ]; then
    return
  fi
  if [ -n "$oldest" ]; then
    fail "tsyn needs macOS $oldest or newer, this computer has macOS $release"
  fi
  fail "this hub has no tsyn for $system on $processor"
}

fetch() {
  if command -v curl >/dev/null 2>&1; then
    curl --fail --silent --show-error --noproxy '*' --output "$2" "$1"
  elif command -v wget >/dev/null 2>&1; then
    http_proxy='' wget -q -O "$2" "$1"
  else
    fail 'curl or wget is needed'
  fi
}

checksum_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum <"$1" | cut -d ' ' -f 1
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 <"$1" | cut -d ' ' -f 1
  else
    fail 'sha256sum or shasum is needed to check the download'
  fi
}

choose_app() {
  chosen_app=''
  while read -r name for_processor minimum checksum; do
    if [ "$for_processor" = "$processor" ] && [ "$minimum" -le "$release" ]; then
      chosen_app=$name
      expected=$checksum
    fi
  done <<APPS
$apps
APPS
  [ "$system" = darwin ] && [ "$wants_app" = yes ] && [ -n "$chosen_app" ]
}

put_app_in_place() {
  [ -w "$applications" ] || applications=$HOME/Applications
  fetch "$hub_url/api/v1/programs/$chosen_app" "$folder/app.tar.gz" || return 1
  [ "$(checksum_of "$folder/app.tar.gz")" = "$expected" ] || return 1
  tar -xzf "$folder/app.tar.gz" -C "$folder" || return 1
  [ -d "$folder/tsynapse.app" ] || return 1
  mkdir -p "$applications" || return 1
  mv "$folder/tsynapse.app" "$applications/tsynapse.app"
}

install_app() {
  for place in "$applications" "$HOME/Applications"; do
    if [ -e "$place/tsynapse.app" ]; then
      echo "tsynapse: the app is already in $place and updates itself"
      return
    fi
  done
  echo "tsynapse: downloading the app"
  if put_app_in_place; then
    echo "tsynapse: the app is in $applications, open tsynapse there"
  else
    echo "tsynapse: this computer is ready, but the app could not be installed. Run the command again to try once more" >&2
  fi
}

main() {
  for option in "$@"; do
    shift
    if [ "$option" = --without-app ]; then
      wants_app=no
    else
      set -- "$@" "$option"
    fi
  done
  if [ "$(id -u)" = 0 ]; then
    fail 'run this as your own user, without sudo, because tsynapse must not run as root. On a computer that has only root, make a user first: adduser ada'
  fi
  [ -n "${HOME:-}" ] && [ -d "$HOME" ] || fail 'your home folder was not found'
  find_system
  choose_program
  folder=$(mktemp -d "$HOME/.tsynapse-install.XXXXXX")
  trap 'rm -rf "$folder"' EXIT
  trap 'exit 1' HUP INT TERM
  echo "tsynapse: downloading $chosen $version"
  fetch "$hub_url/api/v1/programs/$chosen" "$folder/tsyn" || fail 'the download did not finish, run the command again'
  [ "$(checksum_of "$folder/tsyn")" = "$expected" ] || fail 'the download is damaged, run the command again'
  chmod 700 "$folder/tsyn"
  "$folder/tsyn" install --hub="$hub_url" --hub-device="$hub_device" --release-key="$release_key" "$@" </dev/null
  if choose_app; then
    install_app
  fi
}

main "$@"
