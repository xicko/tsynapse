import { spawnSync } from 'node:child_process';
import { writeFile } from 'node:fs/promises';
import { join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

import { chromium } from 'playwright-core';

import { markAsCache } from '../../../scripts/mark-cache.mjs';
import { drawSheet } from './look/sheet.mjs';
import { look } from './look/view.mjs';
import { listPages, readWishes } from './look/wishes.mjs';
import { serveExport } from './serve-export.mjs';

const root = fileURLToPath(new URL('../../..', import.meta.url));
const folder = join(root, '.look');

function buildExport() {
  const task = ['turbo', 'run', 'export:web', '--filter=@tsynapse/mobile'];
  const { status, stdout } = spawnSync('pnpm', [...task, '--output-logs=errors-only'], {
    cwd: root,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'inherit'],
  });
  if (status === 0) return;
  throw new Error(`${stdout}\nThe web export failed: pnpm ${task.join(' ')}`);
}

async function save(name, picture) {
  const file = join(folder, `${name}.png`);
  await writeFile(file, picture);
  return relative(root, file);
}

async function lookAt({ page, steps, views }) {
  markAsCache(folder);
  const { origin, close } = await serveExport(join(root, 'apps/mobile/dist'));
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    const pictures = [];
    for (const view of views) {
      const { picture, found } = await look(browser, origin, page, view, steps);
      pictures.push({ name: view.name, picture });
      console.log(
        `${found.length > 0 ? 'WRONG' : 'ok   '}  ${await save(`${page.name}-${view.name}`, picture)}`,
      );
      for (const fault of found) console.log(`         ${fault}`);
      if (found.length > 0) process.exitCode = 1;
    }
    if (pictures.length > 1) {
      console.log(`all    ${await save(page.name, await drawSheet(browser, pictures))}`);
    }
  } finally {
    await browser.close();
    close();
  }
}

try {
  const wishes = readWishes(process.argv.slice(2));
  if (wishes) {
    buildExport();
    await lookAt(wishes);
  } else {
    console.log(
      `${listPages()}\n\npnpm look <page> [--size phone,window,768x1024] [--theme light,dark]\n  [--data usual,empty,loading,failed,refused,unreachable] [--language en,mn]\n  [--press "Start"] [--type "words"] [--menu "a row"]`,
    );
  }
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
