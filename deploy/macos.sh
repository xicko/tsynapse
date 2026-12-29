has_mac_app() {
  ls "$1"/tsynapse-darwin-*.app.tar.gz >/dev/null 2>&1
}

signer_of() {
  sed -n 's/.*"publicKey": *"\([^"]*\)".*/\1/p' "$1/programs.json"
}

put_mac_app() {
  rm -f "$home/macos/programs.json" "$home/macos"/tsynapse-darwin-*
  cp "$1"/tsynapse-darwin-*.app.tar.gz "$home/macos/"
  cp "$1/programs.json" "$home/macos/programs.json.new"
  chmod -R u=rwX,go=rX "$home/macos"
  mv -f "$home/macos/programs.json.new" "$home/macos/programs.json"
}

keep_mac_app() {
  opened=$project-opened
  docker rm "$opened" >/dev/null 2>&1 || true
  if has_mac_app "$here/programs"; then
    return
  fi
  rm -rf "$home/macos.old"
  if ! docker create --name "$opened" "tsynapse-hub:$1" >/dev/null; then
    say "the app for Macs of $1 could not be kept. Macs get no update of it until you add an app for Macs, see hub.sh --help"
    return
  fi
  docker cp "$opened:/usr/share/tsynapse/programs" "$home/macos.old" >/dev/null || rm -rf "$home/macos.old"
  docker rm "$opened" >/dev/null || true
  if has_mac_app "$home/macos.old"; then
    if [ "$(signer_of "$home/macos.old")" = "$(signer_of "$here/programs")" ]; then
      put_mac_app "$home/macos.old"
      say "this release has no app for Macs, so the hub keeps offering the one of $1"
    else
      say "this release has no app for Macs, and that of $1 is signed with another key"
    fi
  fi
  rm -rf "$home/macos.old"
}

add_mac_app() {
  open_hub alone
  present=$home/releases/$version
  [ -f "$present/programs.json" ] || fail "$version cannot take an app for Macs. Install a newer release on the hub first"
  [ "$(signer_of "$here/programs")" = "$(signer_of "$present")" ] || fail "this app is signed with another key than $version, which the hub runs"
  ! grep -q '"tsynapse-darwin-' "$present/programs.json" || fail "$version has an app for Macs of its own, so nothing was changed"
  put_mac_app "$here/programs"
  say "the hub offers the app for Macs of $(cat "$here/VERSION")"
}
