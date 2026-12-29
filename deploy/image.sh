image_label=tsynapse=hub
pack_system='
set -e
umask 022
system=/tmp/system
own=$system/usr/share/tsynapse
files=$system/var/lib/tsynapse/files
mkdir -p "$own" "$files" "$system/usr/bin" "$system/etc/ssl/certs"
cp -R /release/programs /release/web "$own/"
cp /etc/ssl/certs/ca-certificates.crt "$system/etc/ssl/certs/"
gzip -dc "$own/programs/tsyn-linux-$PROCESSOR.gz" >"$system/usr/bin/tsyn"
chmod -R u=rwX,go=rX "$system"
chmod 755 "$system/usr/bin/tsyn"
chmod 700 "$files"
chown 10001:10001 "$files"
tar -c -C "$system" .
'

database_image() {
  sed -n 's/^ *image: *\(postgres:.*\)$/\1/p' "$1/compose.yml"
}

postgres_of() {
  database_image "$1" | sed -n 's/^postgres:\([0-9]*\).*/\1/p'
}

keep_postgres() {
  [ -f "$1/compose.yml" ] || return 0
  present=$(postgres_of "$1")
  wanted=$(postgres_of "$2")
  [ "$present" = "$wanted" ] || fail "version $3 uses Postgres $wanted, and the data here belongs to Postgres $present. The hub would start empty, so nothing was changed"
}

pack() {
  docker run --rm --init --quiet --log-driver none --network none \
    --security-opt label=disable --volume "$here:/release:ro" --tmpfs /var/lib/postgresql \
    --env "PROCESSOR=$processor" --entrypoint sh \
    "$(database_image "$here")" -c "$pack_system" </dev/null
}

make_image() {
  release=$1
  set -- --change "LABEL $image_label"
  while read -r setting; do
    set -- "$@" --change "$setting"
  done <"$here/image.conf"
  made=$({ { pack && printf 'whole ' >&3; } | docker import "$@" - >&3; } 3>&1) || made=''
  case $made in
    'whole sha256:'*) docker tag "${made#whole }" "tsynapse-hub:$release" ;;
    *)
      forget_loose_images
      return 1
      ;;
  esac
}

forget_loose_images() {
  docker image prune --force --filter "label=$image_label" >/dev/null 2>&1 || true
}

forget_old_releases() {
  previous=$(value_in "$settings" TSYNAPSE_PREVIOUS_VERSION)
  for folder in "$home"/releases/*; do
    release=$(basename "$folder")
    if [ "$release" = "$version" ] || [ "$release" = "$previous" ]; then
      continue
    fi
    if forget_image "$release"; then
      forget_postgres "$folder"
      rm -rf "$folder" || true
    else
      say "Docker did not remove the old version $release. The next update tries it again"
    fi
  done
  forget_loose_images
}

forget_image() {
  docker image rm "tsynapse-hub:$1" >/dev/null 2>&1 || ! docker image inspect "tsynapse-hub:$1" >/dev/null 2>&1
}

forget_postgres() {
  image=$(database_image "$1")
  for release in "$version" "$previous"; do
    [ "$image" != "$(database_image "$home/releases/$release")" ] || return 0
  done
  case $image in
    *@sha256:*) ;;
    *) return 0 ;;
  esac
  case $(docker image inspect --format '{{.RepoTags}}' "$image" 2>/dev/null) in
    *postgres:*) ;;
    *) docker image rm "$image" >/dev/null 2>&1 || true ;;
  esac
}

show_room() {
  postgres=$(docker image inspect --format '{{.Id}}' "$(database_image "$home/releases/$version")" 2>/dev/null || true)
  docker system df -v --format '{{range .Images}}{{println "image" .Repository .Tag .Size .ID}}{{end}}{{range .Volumes}}{{println "volume" .Name "-" .Size}}{{end}}' |
    LC_ALL=C awk -v database="$postgres" -v volumes="${project}_" '
      function bytes(size, unit) {
        unit = size
        sub(/^[0-9.]+/, "", unit)
        return size * (unit == "TB" ? 1e12 : unit == "GB" ? 1e9 : unit == "MB" ? 1e6 : unit == "kB" ? 1e3 : 1)
      }
      function shown(size) {
        return size < 1e9 ? sprintf("%.0f MB", size / 1e6) : sprintf("%.1f GB", size / 1e9)
      }
      $1 == "image" && $2 == "tsynapse-hub" { releases += bytes($4) }
      $1 == "image" && $5 != "" && index(database, $5) { postgres += bytes($4) }
      $1 == "volume" && index($2, volumes) == 1 { data += bytes($4) }
      END {
        if (NR == 0) exit 1
        printf "tsynapse: the hub takes %s of disk space: %s for releases, %s for Postgres and %s for data\n", \
          shown(releases + postgres + data), shown(releases), shown(postgres), shown(data)
      }' || say 'Docker does not say how much disk space the hub takes'
}
