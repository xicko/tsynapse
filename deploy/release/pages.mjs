import { mkdtemp, readdir, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

import { findEngine } from '../../apps/mobile/scripts/hermes/engine.mjs';
import { loadPages } from '../../apps/mobile/scripts/hermes/pages.mjs';
import { checkMapOnPhones } from '../../apps/mobile/scripts/phone-map.mjs';
import { run } from './run.mjs';

const packed = join('assets', 'index.android.bundle');
const webPages = join('assets', 'www.bundle');
const maps = join('app', 'build', 'generated', 'sourcemaps', 'react', 'release');

export async function planPages(sdk, find = findEngine) {
  try {
    return { engine: await find({ sdk }), summary: [] };
  } catch (error) {
    const [reason] = error.message.split('\n');
    const summary = `Android app: nothing loads its pages before the release, Hermes is not here: ${reason}`;
    return { summary: [summary] };
  }
}

export async function checkMap(apk) {
  const folder = await mkdtemp(join(tmpdir(), 'tsynapse-apk-'));
  try {
    run('unzip', ['-q', apk, `${webPages}/*.js`, '-d', folder]);
    const inside = join(folder, webPages);
    const all = await readdir(inside, { recursive: true });
    const names = all.filter((name) => name.endsWith('.js'));
    checkMapOnPhones(await Promise.all(names.map((name) => readFile(join(inside, name), 'utf8'))));
  } finally {
    await rm(folder, { recursive: true, force: true });
  }
}

export async function checkPages(apk, { engine, generated, load = loadPages }) {
  if (!engine) return;
  const folder = await mkdtemp(join(tmpdir(), 'tsynapse-apk-'));
  try {
    run('unzip', ['-q', apk, packed, '-d', folder]);
    const { pages, problems } = await load({
      engine,
      bundle: join(folder, packed),
      map: join(generated, maps, 'index.android.bundle.map'),
    });
    if (problems.length > 0) {
      throw new Error(`the Android app would end on a phone:\n${problems.join('\n')}`);
    }
    console.log(`Hermes loads all ${pages} pages of the Android app`);
  } finally {
    await rm(folder, { recursive: true, force: true });
  }
}
