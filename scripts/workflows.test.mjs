import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const github = fileURLToPath(new URL('../.github', import.meta.url));

function filesIn(folder) {
  return readdirSync(join(github, folder), { recursive: true })
    .filter((name) => name.endsWith('.yml'))
    .map((name) => [name, readFileSync(join(github, folder, name), 'utf8')]);
}

test('an action from outside is named by its commit, because a tag can be moved', () => {
  for (const [name, text] of [...filesIn('workflows'), ...filesIn('actions')]) {
    for (const [, used] of text.matchAll(/^\s*(?:- )?uses: (.+)$/gm)) {
      assert.match(used, /^(?:\.\/|[\w./-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+$)/, `${name}: ${used}`);
    }
  }
});

test('a workflow may only read, and holds nothing worth stealing', () => {
  for (const [name, text] of filesIn('workflows')) {
    assert.match(text, /^permissions:\n {2}contents: read\n\n/m, name);
    assert.doesNotMatch(text, /: write|pull_request_target|workflow_run|secrets\./, name);
  }
});
