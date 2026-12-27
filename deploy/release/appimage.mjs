import { createHash, randomUUID } from 'node:crypto';
import { mkdir, readFile, rename, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';

import { cachesFolder } from '../../scripts/caches.mjs';

const github = 'https://github.com';
const ofTauri = `${github}/tauri-apps/binary-releases/releases/download`;
const plugin = `${github}/linuxdeploy/linuxdeploy-plugin-appimage/releases/download/1-alpha-20250213-1`;
const runtime = `${github}/AppImage/type2-runtime/releases/download/20251108`;
const nowhere = 'http://127.0.0.1:9';

const checksums = {
  x86_64: {
    start: 'f30140a43a0a59e46db21bdefdf749b9e9f2c6946e92afabbacf98b8ae73fb4f',
    deploy: '36a2d7e274d12e1050d0e9ecfe11d339ed54720b2bec464c286d53f8b07f5c62',
    plugin: '992d502a248e14ab185448ddf6f6e7d25558cb84d4623c354c3af350c25fccb3',
    runtime: '2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d',
  },
  aarch64: {
    start: '072f17c0895a85c490282fe5395c5007e5fc75da727e553b3b8fb680feb11578',
    deploy: '556ab80baa98e600aa80f0dcedfb70bca0e1ce7e9f147fb345be3fcc3e91b2b1',
    plugin: '83c292149274965a865dcd44c135cfca8ba28c6b7de3eb628d4b8b5f248af17c',
    runtime: '00cbdfcf917cc6c0ff6d3347d59e0ca1f7f45a6df1a428a0d6d8a78664d87444',
  },
};

export function toolsOf(processor) {
  const sums = checksums[processor];
  const deploy = `linuxdeploy-07333c6-${processor}`;
  return {
    start: {
      file: `AppRun-${processor}`,
      address: `${ofTauri}/apprun-old/AppRun-${processor}`,
      sha256: sums.start,
    },
    deploy: {
      file: join(deploy, `${deploy}.AppImage`),
      address: `${ofTauri}/linuxdeploy-07333c6/linuxdeploy-${processor}.AppImage`,
      sha256: sums.deploy,
    },
    plugin: {
      file: join(
        `linuxdeploy-plugin-appimage-${processor}`,
        'linuxdeploy-plugin-appimage.AppImage',
      ),
      address: `${plugin}/linuxdeploy-plugin-appimage-${processor}.AppImage`,
      sha256: sums.plugin,
    },
    runtime: {
      file: `runtime-20251108-${processor}`,
      address: `${runtime}/runtime-${processor}`,
      sha256: sums.runtime,
    },
  };
}

async function isKnown(path, sha256) {
  try {
    return digestOf(await readFile(path)) === sha256;
  } catch (error) {
    if (error.code === 'ENOENT') return false;
    throw error;
  }
}

const digestOf = (content) => createHash('sha256').update(content).digest('hex');

async function download(address) {
  const answer = await fetch(address);
  if (!answer.ok) throw new Error(`${address} answered ${answer.status}`);
  return Buffer.from(await answer.arrayBuffer());
}

async function put({ address, sha256 }, path, get) {
  if (await isKnown(path, sha256)) return;
  const content = await get(address);
  if (digestOf(content) !== sha256) {
    throw new Error(`${address} is not the program that a release may use, so nothing was built`);
  }
  await mkdir(dirname(path), { recursive: true });
  const unfinished = `${path}.${randomUUID()}`;
  await writeFile(unfinished, content, { mode: 0o755, flush: true });
  await rename(unfinished, path);
}

export async function prepareAppImage({
  processor,
  folder = join(cachesFolder(), 'tauri'),
  tools = toolsOf(processor),
  get = download,
}) {
  for (const tool of Object.values(tools)) await put(tool, join(folder, tool.file), get);
  return {
    LDAI_RUNTIME_FILE: join(folder, tools.runtime.file),
    TAURI_BUNDLER_TOOLS_GITHUB_MIRROR: nowhere,
  };
}
