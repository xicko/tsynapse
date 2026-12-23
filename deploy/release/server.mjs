import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { closeSync, createReadStream, openSync } from 'node:fs';
import { readFile, writeFile } from 'node:fs/promises';
import { basename, join } from 'node:path';
import { pipeline } from 'node:stream/promises';

const hostName = 'server';
const hostPattern = /^[0-9A-Za-z_][0-9A-Za-z_.@:/[\]-]{0,254}$/;
const sshFailed = 255;

const installation = `
set -eu
folder=$(mktemp -d "$HOME/.tsynapse-release.XXXXXX")
trap 'rm -rf "$folder"' EXIT
trap 'exit 1' HUP INT PIPE TERM
cat >"$folder/release.tar.gz"
if ! printf '%s  %s\\n' "$1" "$folder/release.tar.gz" | sha256sum -c - >/dev/null 2>&1; then
  echo 'tsynapse: the release did not arrive whole, so nothing was changed' >&2
  exit 1
fi
tar -xzf "$folder/release.tar.gz" -C "$folder"
rm -f "$folder/release.tar.gz"
"$folder/$2/hub.sh" install </dev/null
`;

export async function findHost({ named, folder, environment = process.env }) {
  const host = named || environment.TSYN_RELEASE_HOST || (await rememberedHost(folder));
  if (!host) {
    throw new Error(
      'name the computer of the hub once, as ssh knows it: pnpm release --install --host <name>',
    );
  }
  if (!hostPattern.test(host)) throw new Error(`${host} is not a name for ssh`);
  return host;
}

async function rememberedHost(folder) {
  try {
    return (await readFile(join(folder, hostName), 'utf8')).trim();
  } catch (error) {
    if (error.code === 'ENOENT') return '';
    throw error;
  }
}

export async function rememberHost(folder, host) {
  await writeFile(join(folder, hostName), `${host}\n`, { mode: 0o600 });
}

function ssh(host, command, input) {
  const { status, error } = spawnSync('ssh', ['--', host, command], {
    stdio: [input, 'inherit', 'inherit'],
  });
  if (error) throw new Error(`ssh could not be started: ${error.message}`);
  return status ?? sshFailed;
}

function quoted(text) {
  return `'${text.replaceAll("'", `'\\''`)}'`;
}

export function checkHost(host) {
  if (ssh(host, 'docker version >/dev/null', 'ignore') !== 0)
    throw new Error(`${host} cannot be reached with ssh, or docker does not answer there`);
}

export async function installOn(host, archive) {
  const hash = createHash('sha256');
  await pipeline(createReadStream(archive), hash);
  const name = basename(archive, '.tar.gz');
  const words = [installation, 'tsynapse', hash.digest('hex'), name].map(quoted);
  const input = openSync(archive, 'r');
  try {
    return ssh(host, `sh -c ${words.join(' ')}`, input);
  } finally {
    closeSync(input);
  }
}

export function explainStatus(host, status) {
  if (status === sshFailed)
    return `the connection to ${host} broke off. Look there with: ~/tsynapse/hub.sh status`;
  return `the release was not installed on ${host}`;
}
