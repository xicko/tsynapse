import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import { contractIdOf } from '../../packages/api/scripts/contract-id.cjs';

test('only another content is another contract, not another look of the same', (t) => {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-contract-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const idOf = (text) => {
    const file = join(folder, 'openapi.json');
    writeFileSync(file, text);
    return contractIdOf(file);
  };
  const id = idOf('{"paths":{"/notes":{}}}');
  assert.match(id, /^[0-9a-f]{16}$/);
  assert.equal(idOf('{\n  "paths": { "/notes": {} }\n}\n'), id);
  assert.notEqual(idOf('{"paths":{"/files":{}}}'), id);
});
