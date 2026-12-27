import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readdirSync, realpathSync, rmSync, writeFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { dirname, join, parse } from 'node:path';
import { after, test } from 'node:test';
import { fileURLToPath } from 'node:url';

const again = fileURLToPath(new URL('again/index.js', import.meta.url));
const { resolve } = createRequire(import.meta.url);
const jest = join(dirname(resolve('jest/package.json')), 'bin/jest.js');
const outside = realpathSync(mkdtempSync(join(tmpdir(), 'again-')));
after(() => rmSync(outside, { recursive: true, force: true }));

const tells = (file) => `require('node:fs').writeFileSync('${file}.ran', '');`;

function newPackage(name, tests) {
  const folder = join(outside, name);
  mkdirSync(folder);
  const write = (file, text) => writeFileSync(join(folder, file), text);
  write('package.json', '{}');
  write(
    'jest.config.js',
    `module.exports = require(${JSON.stringify(again)}).againWhatFailed({ transform: {} });`,
  );
  for (const [file, passes] of Object.entries(tests)) {
    write(`${file}.test.js`, `${tells(file)} test('${file}', () => expect(${passes}).toBe(true));`);
  }
  return {
    write,
    run(lists = join(outside, 'lists')) {
      const { status, stderr } = spawnSync(process.execPath, [jest, '--ci'], {
        cwd: folder,
        env: { ...process.env, FAILED_TESTS: lists },
        encoding: 'utf8',
      });
      const ran = readdirSync(folder).filter((file) => file.endsWith('.ran'));
      ran.forEach((file) => rmSync(join(folder, file)));
      return { passes: status === 0, ran: ran.map((file) => parse(file).name), said: stderr };
    },
  };
}

test('the second run has only the files that failed in the first', () => {
  const one = newPackage('one', { bad: false, good: true });
  assert.deepEqual(one.run().ran, ['bad', 'good']);
  const second = one.run();
  assert.deepEqual([second.passes, second.ran], [false, ['bad']], second.said);
  one.write('bad.test.js', `${tells('bad')} test('bad', () => undefined);`);
  const third = one.run();
  assert.deepEqual([third.passes, third.ran], [true, ['bad']], third.said);
});

test('a file that cannot be loaded counts as failed', () => {
  const broken = newPackage('broken', { good: true });
  broken.write('lost.test.js', `${tells('lost')} require('./nowhere');`);
  assert.equal(broken.run().passes, false);
  const second = broken.run();
  assert.deepEqual([second.passes, second.ran], [false, ['lost']], second.said);
});

test('without the wish each run has every file', () => {
  const usual = newPackage('usual', { bad: false, good: true });
  for (const { ran, said } of [usual.run(''), usual.run('')]) {
    assert.deepEqual(ran, ['bad', 'good'], said);
  }
});
