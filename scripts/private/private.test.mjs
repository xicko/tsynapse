import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { newProject } from '../verify/testing/project.mjs';
import { withoutRepository } from '../verify/tools.mjs';
import { openFinder } from './find.mjs';

const program = fileURLToPath(new URL('../check-private.mjs', import.meta.url));
const ofCommits = fileURLToPath(new URL('../check-commit.mjs', import.meta.url));

async function newCheck(t, words = '# people\nAda Lovelace\nattic-pc\n100.72.3.\n') {
  const project = await newProject(t);
  const { folder, git, outside, write } = project;
  write('server/go.mod', 'module github.com/lovelace/engine/server\n');
  git('add', '--all');
  git('commit', '--quiet', '--message', 'chore(server): name the module');
  if (words) write('../config/private-words.txt', words);
  return {
    ...project,
    run(given, { input = '', script = program } = {}) {
      const { status, stderr } = spawnSync(process.execPath, [script, ...given], {
        cwd: folder,
        encoding: 'utf8',
        env: { ...withoutRepository(process.env), XDG_CONFIG_HOME: join(outside, 'config') },
        input,
      });
      return { passes: status === 0, lines: stderr.trim().split('\n').filter(Boolean) };
    },
  };
}

test('finds what is real and lets invented examples pass', () => {
  const find = openFinder({ folder: '.' });
  const glue = (...parts) => parts.join('');
  for (const [real, invented] of [
    [
      glue('jo', '@', 'somewhere.org'),
      'me@example.com, git@github.com:a/b, pkg@1.2.3, this@Some.place',
    ],
    [glue('/home/', 'johanna/x'), '/home/me/x, $HOME/x, src/home/header.tsx'],
    [glue('C:\\Users\\', 'Johanna'), 'C:\\Users\\me'],
    [glue('box.tail1a2b', '.ts.net'), 'laptop.example.ts.net'],
    [glue('100.', '101.102.103'), '100.64.0.7, 100.100.100.100, 1.100.101.102.103'],
    [glue('fd7a:115c:a1e0', '::1a2b:3c4d'), 'fd7a:115c:a1e0::7, fd7a:115c:a1e0:b1a:0:7:a9fe:a9fe'],
    [glue('nAb1Cd2Ef3G11', 'CNTRL'), 'nLAPTOP1CNTRL'],
    [glue('3c:22:fb', ':12:34:56'), '00:00:5e:00:53:01, 02:42:00:00:00:01'],
    [glue('serial: ZX1', 'G22ABCD'), 'serial: 0123456789ABCDEF, SHA256SUMS'],
    [glue('R58M', '12ABCDE'), 'REQUESTED11'],
  ]) {
    assert.equal(find(real).length, 1, real);
    assert.deepEqual(find(invented), [], invented);
  }
});

test('finds the words of the list and never repeats them', async (t) => {
  const { run } = await newCheck(t);
  const text =
    'For ada  lovelace\nATTIC_PC sleeps\nlovelace/engine, com.lovelace.engine\n100.72.3.9';
  const { passes, lines } = run(['-'], { input: text });
  assert.equal(passes, false);
  assert.deepEqual(lines.slice(0, -1), [
    'the text:1: a private word, line 2 of the list on this computer',
    'the text:2: a private word, line 3 of the list on this computer',
    'the text:4: a private word, line 4 of the list on this computer',
  ]);
  assert.match(lines.at(-1), /as if a stranger read it.*notes\.local\.md/);
  assert.ok(run(['-'], { input: 'An attic, a pc and Adam' }).passes);
});

test('looks only at what a change adds, in names, lines and messages', async (t) => {
  const { folder, git, run, write } = await newCheck(t);
  write('old.txt', 'attic-pc\nsecond\n');
  git('add', '--all');
  git('commit', '--quiet', '--message', 'test(tools): write attic-pc');
  git('push', '--quiet', 'origin', 'HEAD:main');
  git('update-ref', 'refs/remotes/origin/main', 'HEAD');

  write('old.txt', 'attic-pc\nchanged\n');
  write('attic-pc.txt', '++ b/one\nof attic-pc\n');
  write('scripts/private/look.mjs', '\n');
  git('add', '--all');
  const found = ['attic-pc.txt: ', 'attic-pc.txt:2: '];
  const says = (...given) => run(...given).lines.filter((line) => line.includes('a private'));
  const word = 'a private word, line 3 of the list on this computer';
  assert.deepEqual(
    says(['--staged']),
    found.map((place) => place + word),
  );

  git('commit', '--quiet', '--message', 'test(tools): add\n\nFor the attic pc.');
  const commit = git('-C', folder, 'rev-parse', '--short', 'HEAD');
  assert.deepEqual(
    says(['--range', 'origin/main..HEAD'], { script: ofCommits }),
    [`commit ${commit}:3: `, ...found].map((place) => place + word),
  );
  write('message', 'test(tools): add\n\nattic-pc\n# attic-pc\n');
  assert.deepEqual(says(['--file', 'message'], { script: ofCommits }), [`the message:3: ${word}`]);
  const title = 'test(tools): add attic-pc';
  assert.deepEqual(says(['--title', title], { script: ofCommits }), [`the title:1: ${word}`]);
});

test('without a list the general patterns still hold', async (t) => {
  const { run } = await newCheck(t, '');
  const { passes, lines } = run(['-'], { input: 'attic-pc' });
  assert.equal(passes, true);
  assert.equal(lines.length, 1);
  assert.match(lines[0], /There is no .*private-words\.txt here, so only general patterns/);
});
