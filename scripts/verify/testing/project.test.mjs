import assert from 'node:assert/strict';
import { join } from 'node:path';
import { test } from 'node:test';

import { newProject } from './project.mjs';

test('the project of a test leaves the repository alone that Git started it for', async (t) => {
  const real = await newProject(t);
  const before = real.git('config', '--local', '--list');
  process.env.GIT_DIR = join(real.folder, '.git');
  t.after(() => delete process.env.GIT_DIR);
  const project = await newProject(t);
  assert.equal(project.git('rev-parse', '--absolute-git-dir'), join(project.folder, '.git'));
  assert.equal(real.git('config', '--local', '--list'), before);
});
