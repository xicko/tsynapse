import { existsSync } from 'node:fs';
import { chmod, copyFile, readdir, readFile, rename } from 'node:fs/promises';
import { delimiter, join, resolve } from 'node:path';

import { prepareAppImage } from './appimage.mjs';
import { withMacCertificate } from './mac-certificate.mjs';
import { root, run } from './run.mjs';
import { refuseReadable } from './signing.mjs';
import { languageOf, searchPath } from './targets.mjs';
import { desktopVersion } from './versions.mjs';

const keyName = 'desktop.key';
const crate = join(root, 'apps', 'desktop', 'src-tauri');
const cli = ['--filter', '@tsynapse/desktop', 'exec', 'tauri'];

const packages = {
  darwin: [{ bundle: 'app', folder: 'macos', extension: '.app.tar.gz' }],
  windows: [{ bundle: 'nsis', folder: 'nsis', extension: '-setup.exe' }],
  linux: [
    { bundle: 'deb', folder: 'deb', extension: '.deb' },
    { bundle: 'appimage', folder: 'appimage', extension: '.AppImage' },
  ],
};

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

export function desktopSettings({ version, publicKey, identity }) {
  return {
    version,
    bundle: {
      createUpdaterArtifacts: true,
      ...(identity && { macOS: { signingIdentity: identity } }),
    },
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

export async function buildDesktop({ target, key, certificate, version, builtAt, folder }) {
  const ownVersion = desktopVersion(builtAt);
  const wanted = packages[target.os];
  const ofMac = target.os === 'darwin' ? certificate : undefined;
  const settings = JSON.stringify(
    desktopSettings({
      version: ownVersion,
      publicKey: key.publicKey,
      identity: ofMac?.identity,
    }),
  );
  console.log(`build the desktop app for ${target.triple}`);
  const environment = {
    ...languageOf(),
    PATH: searchPath().join(delimiter),
    TSYN_RELEASE: version,
    TSYN_BUILT_AT: String(builtAt),
  };
  const options = ['--ci', '--target', target.triple, '--config', settings];
  const runner = target.runner ? ['--runner', target.runner] : [];
  const locked = ['--', '--locked'];
  run('pnpm', [...cli, 'build', '--no-bundle', ...options, ...runner, ...locked], { environment });
  const [processor] = target.triple.split('-');
  const ofAppImage = target.os === 'linux' ? await prepareAppImage({ processor }) : {};
  const bundles = wanted.map(({ bundle }) => bundle).join(',');
  const sign = () =>
    run('pnpm', [...cli, 'bundle', ...options, '--bundles', bundles], {
      environment: { ...environment, ...ofAppImage, ...key.environment },
    });
  if (ofMac) await withMacCertificate(ofMac, sign);
  else sign();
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
