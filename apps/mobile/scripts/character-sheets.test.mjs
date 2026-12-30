import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { PNG } from 'pngjs';

const folder = join(import.meta.dirname, '../assets/characters');
const cell = 64;
const columns = 4;
const comesTooClose = { 'chinchilla-cat.png': [28, 29, 30, 31] };

function sidesTouched({ data, width }, place) {
  const left = (place % columns) * cell;
  const top = Math.floor(place / columns) * cell;
  const last = cell - 1;
  const isDrawn = (x, y) => data[((top + y) * width + left + x) * 4 + 3] > 0;
  const along = Array.from({ length: cell }, (_, at) => at);
  return Object.entries({
    left: (at) => isDrawn(0, at),
    right: (at) => isDrawn(last, at),
    top: (at) => isDrawn(at, 0),
    bottom: (at) => isDrawn(at, last),
  })
    .filter(([, touches]) => along.some(touches))
    .map(([side]) => side);
}

for (const name of readdirSync(folder)) {
  test(`${name} keeps every pose away from the edge of its cell`, () => {
    const sheet = PNG.sync.read(readFileSync(join(folder, name)));
    assert.equal(sheet.width, columns * cell);
    assert.equal(sheet.height % cell, 0);
    const touching = Array.from({ length: (sheet.height / cell) * columns }, (_, place) => place)
      .filter((place) => !comesTooClose[name]?.includes(place))
      .map((place) => [place, sidesTouched(sheet, place)])
      .filter(([, sides]) => sides.length > 0);
    assert.deepEqual(touching, []);
  });
}
