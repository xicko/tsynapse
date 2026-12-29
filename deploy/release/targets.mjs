import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { arch, homedir, platform } from 'node:os';
import { delimiter, join } from 'node:path';

import { cachesFolder } from '../../scripts/caches.mjs';

const targets = [
  { triple: 'aarch64-apple-darwin', hosts: ['darwin'], os: 'darwin', arch: 'arm64' },
  { triple: 'x86_64-apple-darwin', hosts: ['darwin'], os: 'darwin', arch: 'amd64' },
  {
    triple: 'x86_64-pc-windows-msvc',
    hosts: ['darwin', 'linux'],
    os: 'windows',
    arch: 'amd64',
    runner: 'cargo-xwin',
    compiler: { darwin: 'clang-cl', linux: 'clang' },
  },
  {
    triple: 'aarch64-unknown-linux-gnu',
    hosts: ['linux'],
    cpu: 'arm64',
    os: 'linux',
    arch: 'arm64',
  },
  { triple: 'x86_64-unknown-linux-gnu', hosts: ['linux'], cpu: 'x64', os: 'linux', arch: 'amd64' },
];

const windowsTools = ['makensis', 'lld-link', 'llvm-rc'];
const windowsToolsFrom = {
  darwin: 'brew install llvm lld makensis',
  linux: 'sudo apt install clang lld llvm nsis',
};
const linuxLibraries = ['webkit2gtk-4.1', 'librsvg-2.0'];
const linuxLibrariesFrom =
  'sudo apt install build-essential file libayatana-appindicator3-dev librsvg2-dev libssl-dev libwebkit2gtk-4.1-dev libxdo-dev';

const toolFolders = ['/opt/homebrew/opt/llvm/bin', '/usr/local/opt/llvm/bin'];

export function searchPath() {
  const folders = [...(process.env.PATH ?? '').split(delimiter), ...toolFolders];
  return folders.filter((folder) => folder && existsSync(folder));
}

function hasProgram(name) {
  return searchPath().some((folder) => existsSync(join(folder, name)));
}

function hasLibrary(name) {
  const { status, error } = spawnSync('pkg-config', ['--exists', name], { stdio: 'ignore' });
  return !error && status === 0;
}

export function microsoftFiles({
  system = platform(),
  home = homedir(),
  environment = process.env,
} = {}) {
  const caches = cachesFolder({ system, home, environment });
  return join(environment.XWIN_CACHE_DIR || join(caches, 'cargo-xwin'), 'xwin', 'DONE');
}

export function missingWebView(system = platform(), hasThisLibrary = hasLibrary) {
  if (system !== 'linux' || linuxLibraries.every(hasThisLibrary)) return undefined;
  return `the libraries of the web view are not installed. Run: ${linuxLibrariesFrom}`;
}

function lackOf({ triple, os, runner, compiler }, system, known) {
  if (!known.isInstalled(triple)) return `rustup target add ${triple}`;
  if (os === 'linux' && !linuxLibraries.every(known.hasLibrary)) return linuxLibrariesFrom;
  if (os !== 'windows') return undefined;
  if (![...windowsTools, compiler[system]].every(known.isThere)) return windowsToolsFrom[system];
  if (!known.isThere(runner)) return `cargo install --locked ${runner}`;
  if (!known.hasMicrosoftFiles()) return 'cargo xwin cache xwin';
  return undefined;
}

export function desktopTargets({
  system = platform(),
  cpu = arch(),
  isInstalled = hasRustFor,
  isThere = hasProgram,
  hasLibrary: hasThisLibrary = hasLibrary,
  hasMicrosoftFiles = () => existsSync(microsoftFiles()),
} = {}) {
  const own = targets.filter(
    (target) => target.hosts.includes(system) && (!target.cpu || target.cpu === cpu),
  );
  if (own.length === 0) {
    throw new Error('the desktop app of a release is built on macOS or Linux');
  }
  const known = { isInstalled, isThere, hasLibrary: hasThisLibrary, hasMicrosoftFiles };
  const checked = own.map((target) => ({ target, command: lackOf(target, system, known) }));
  return {
    ready: checked.filter(({ command }) => !command).map(({ target }) => target),
    missing: checked
      .filter(({ command }) => command)
      .map(({ target, command }) => ({ triple: target.triple, os: target.os, command })),
    buildsForMacs: own.some(({ os }) => os === 'darwin'),
  };
}

function hasRustFor(triple) {
  const { stdout, error } = spawnSync('rustc', ['--print', 'target-libdir', '--target', triple], {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'ignore'],
  });
  if (error) throw new Error('the desktop app needs Rust, and rustc was not found');
  return existsSync(stdout.trim());
}

export function languageOf(environment = process.env, system = platform()) {
  const isChosen = ['LC_ALL', 'LC_CTYPE', 'LANG'].some((name) => environment[name]);
  return isChosen ? {} : { LANG: system === 'darwin' ? 'en_US.UTF-8' : 'C.UTF-8' };
}
