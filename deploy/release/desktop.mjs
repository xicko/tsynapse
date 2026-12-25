import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { chmod, copyFile, readdir, readFile, rename } from 'node:fs/promises';
import { arch, homedir, platform } from 'node:os';
import { delimiter, join, resolve } from 'node:path';

import { root, run } from './run.mjs';
import { refuseReadable } from './signing.mjs';
import { desktopVersion } from './versions.mjs';

const keyName = 'desktop.key';
const crate = join(root, 'apps', 'desktop', 'src-tauri');
const cli = ['--filter', '@tsynapse/desktop', 'exec', 'tauri'];

const targets = [
  { triple: 'aarch64-apple-darwin', host: 'darwin', os: 'darwin', arch: 'arm64' },
  { triple: 'x86_64-apple-darwin', host: 'darwin', os: 'darwin', arch: 'amd64' },
  {
    triple: 'x86_64-pc-windows-msvc',
    host: 'darwin',
    os: 'windows',
    arch: 'amd64',
    runner: 'cargo-xwin',
    programs: ['cargo-xwin', 'makensis', 'lld-link', 'clang-cl', 'llvm-rc'],
  },
  { triple: 'aarch64-unknown-linux-gnu', host: 'linux', cpu: 'arm64', os: 'linux', arch: 'arm64' },
  { triple: 'x86_64-unknown-linux-gnu', host: 'linux', cpu: 'x64', os: 'linux', arch: 'amd64' },
];

const packages = {
  darwin: [{ bundle: 'app', folder: 'macos', extension: '.app.tar.gz' }],
  windows: [{ bundle: 'nsis', folder: 'nsis', extension: '-setup.exe' }],
  linux: [
    { bundle: 'deb', folder: 'deb', extension: '.deb' },
    { bundle: 'appimage', folder: 'appimage', extension: '.AppImage' },
  ],
};

const toolFolders = ['/opt/homebrew/opt/llvm/bin', '/usr/local/opt/llvm/bin'];

function searchPath() {
  const folders = [...(process.env.PATH ?? '').split(delimiter), ...toolFolders];
  return folders.filter((folder) => folder && existsSync(folder));
}

function hasProgram(name) {
  return searchPath().some((folder) => existsSync(join(folder, name)));
}

function microsoftFiles() {
  const folder = process.env.XWIN_CACHE_DIR ?? join(homedir(), 'Library', 'Caches', 'cargo-xwin');
  return join(folder, 'xwin', 'DONE');
}

function lackOf({ triple, programs = [], runner }, { isInstalled, isThere, hasMicrosoftFiles }) {
  if (!isInstalled(triple)) return `rustup target add ${triple}`;
  if (programs.some((program) => !isThere(program))) {
    return 'brew install llvm lld makensis && cargo install --locked cargo-xwin';
  }
  if (runner && !hasMicrosoftFiles()) return 'cargo xwin cache xwin';
  return undefined;
}

export function desktopTargets({
  system = platform(),
  cpu = arch(),
  isInstalled = hasRustFor,
  isThere = hasProgram,
  hasMicrosoftFiles = () => existsSync(microsoftFiles()),
} = {}) {
  const possible = targets.filter((target) => target.host === system);
  const own = possible.filter((target) => !target.cpu || target.cpu === cpu);
  if (own.length === 0) {
    throw new Error('the desktop app of a release is built on macOS or Linux');
  }
  const known = { isInstalled, isThere, hasMicrosoftFiles };
  const checked = own.map((target) => ({ target, command: lackOf(target, known) }));
  return {
    ready: checked.filter(({ command }) => !command).map(({ target }) => target),
    missing: checked
      .filter(({ command }) => command)
      .map(({ target, command }) => ({ triple: target.triple, command })),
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

export async function desktopKey(folder) {
  const path = join(folder, keyName);
  const publicPath = `${path}.pub`;
  const isNew = !existsSync(path);
  if (isNew) await createKey(path);
  await refuseReadable(path);
  if (!existsSync(publicPath)) throw new Error(`${publicPath} is missing, it belongs to ${path}`);
  return {
    isNew,
    publicKey: (await readFile(publicPath, 'utf8')).trim(),
    environment: {
      TAURI_SIGNING_PRIVATE_KEY: (await readFile(path, 'utf8')).trim(),
      TAURI_SIGNING_PRIVATE_KEY_PASSWORD: '',
    },
  };
}

async function createKey(path) {
  const unfinished = `${path}.new`;
  run('pnpm', [...cli, 'signer', 'generate', '--ci', '--force', '-w', unfinished], { read: true });
  await chmod(unfinished, 0o600);
  await rename(`${unfinished}.pub`, `${path}.pub`);
  await rename(unfinished, path);
}

export function desktopSettings({ version, publicKey }) {
  return {
    version,
    bundle: { createUpdaterArtifacts: true },
    plugins: {
      updater: {
        pubkey: publicKey,
        endpoints: [],
        dangerousInsecureTransportProtocol: true,
        requireSignedVersion: true,
      },
    },
  };
}

export async function buildDesktop({ target, key, version, builtAt, folder }) {
  const ownVersion = desktopVersion(builtAt);
  const wanted = packages[target.os];
  const settings = JSON.stringify(
    desktopSettings({ version: ownVersion, publicKey: key.publicKey }),
  );
  console.log(`build the desktop app for ${target.triple}`);
  const bundles = wanted.map(({ bundle }) => bundle).join(',');
  run(
    'pnpm',
    [
      ...cli,
      'build',
      '--ci',
      ...(target.runner ? ['--runner', target.runner] : []),
      '--target',
      target.triple,
      '--bundles',
      bundles,
      '--config',
      settings,
    ],
    {
      environment: {
        ...key.environment,
        PATH: searchPath().join(delimiter),
        TSYN_RELEASE: version,
        TSYN_BUILT_AT: String(builtAt),
      },
    },
  );
  const { bundle } = JSON.parse(await readFile(join(crate, 'tauri.conf.json'), 'utf8'));
  const output = resolve(process.env.CARGO_TARGET_DIR ?? join(crate, 'target'), target.triple);
  const apps = [];
  for (const kind of wanted) {
    const from = await findPackage(join(output, 'release', 'bundle', kind.folder), {
      ...kind,
      version: ownVersion,
    });
    const name = `tsynapse-${target.os}-${target.arch}${kind.extension.toLowerCase()}`;
    await copyFile(from, join(folder, name));
    apps.push({
      name,
      os: target.os,
      arch: target.arch,
      bundle: kind.bundle,
      version: ownVersion,
      ...(target.os === 'darwin' && { minimumSystem: bundle.macOS.minimumSystemVersion }),
      signature: (await readFile(`${from}.sig`, 'utf8')).trim(),
    });
  }
  return apps;
}

export async function findPackage(folder, { extension, bundle, version }) {
  const files = await readdir(folder);
  const found = files.find(
    (file) => file.endsWith(extension) && (bundle === 'app' || file.includes(`_${version}_`)),
  );
  if (!found) throw new Error(`${folder} has no ${extension} of ${version}`);
  if (!files.includes(`${found}.sig`)) throw new Error(`${join(folder, found)} is not signed`);
  return join(folder, found);
}
