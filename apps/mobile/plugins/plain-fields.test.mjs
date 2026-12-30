import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

import withPlainFields from './plain-fields.js';

const config = withPlainFields({ name: 'app', slug: 'app' });

function projectWith(t, drawable) {
  const platformProjectRoot = mkdtempSync(join(tmpdir(), 'plain-fields-'));
  t.after(() => rmSync(platformProjectRoot, { recursive: true, force: true }));
  const folder = join(platformProjectRoot, 'app/src/main/res/drawable');
  mkdirSync(folder, { recursive: true });
  const path = join(folder, 'rn_edit_text_material.xml');
  writeFileSync(path, drawable);
  const run = () =>
    config.mods.android.dangerous({
      ...config,
      modRequest: { modName: 'dangerous', platformProjectRoot, projectRoot: platformProjectRoot },
    });
  return { run, read: () => readFileSync(path, 'utf8') };
}

test('Android draws no line below a field, and the field keeps its size', async (t) => {
  const { run, read } = projectWith(
    t,
    `<inset android:insetTop="@dimen/top"><selector>
  <!-- <item android:drawable="@drawable/abc_textfield_default_mtrl_alpha"/> -->
  <item android:state_enabled="false" android:drawable="@drawable/abc_textfield_default_mtrl_alpha"/>
  <item android:drawable="@drawable/abc_textfield_activated_mtrl_alpha"/>
</selector></inset>`,
  );
  await run();
  const first = read();
  assert.match(first, /insetTop="@dimen\/top"/);
  assert.equal(first.match(/<nine-patch [^>]*android:alpha="0"\/>/g).length, 2);
  assert.doesNotMatch(first, /android:drawable=/);
  await run();
  assert.equal(read(), first);
});

test('another drawing of the line is noticed', async (t) => {
  await assert.rejects(() => projectWith(t, '<selector/>').run(), /in another way now/);
});
