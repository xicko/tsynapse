import assert from 'node:assert/strict';
import { existsSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import withCacheMark from './cache-mark.js';

test('the generated projects of both systems are marked as made again', async (t) => {
  const top = mkdtempSync(join(tmpdir(), 'cache-mark-'));
  t.after(() => rmSync(top, { recursive: true, force: true }));
  const config = withCacheMark({ name: 'app', slug: 'app' });
  for (const system of ['android', 'ios']) {
    const platformProjectRoot = join(top, system);
    await config.mods[system].dangerous({
      ...config,
      modRequest: { modName: 'dangerous', platformProjectRoot, projectRoot: top },
    });
    assert.ok(existsSync(join(platformProjectRoot, 'CACHEDIR.TAG')), system);
  }
});
