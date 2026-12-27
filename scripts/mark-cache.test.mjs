import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, statSync, utimesSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const program = fileURLToPath(new URL('mark-cache.mjs', import.meta.url));

test('a folder says itself that it can be made again, and a second run leaves it alone', (t) => {
  const top = mkdtempSync(join(tmpdir(), 'mark-cache-'));
  t.after(() => rmSync(top, { recursive: true, force: true }));
  const folders = [join(top, 'bin'), join(top, 'gen/schemas')];
  execFileSync(process.execPath, [program, ...folders]);
  const marks = folders.map((folder) => join(folder, 'CACHEDIR.TAG'));
  for (const mark of marks) {
    assert.match(readFileSync(mark, 'utf8'), /^Signature: 8a477f597d28d172789f06886806bc55\n/);
    utimesSync(mark, 1, 1);
  }
  execFileSync(process.execPath, [program, ...folders]);
  assert.deepEqual(
    marks.map((mark) => statSync(mark).mtimeMs),
    [1000, 1000],
  );
});
