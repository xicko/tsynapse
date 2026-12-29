import assert from 'node:assert/strict';
import { chmodSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { explain } from '../reason.mjs';
import { newProject } from '../verify/testing/project.mjs';
import { withoutRepository } from '../verify/tools.mjs';
import { readRequest } from './request-text.mjs';

const noConnection = 'echo "no such host" >&2; exit 1';

async function newHistory(t, { gh = noConnection, secondsApart = 60 } = {}) {
  let second = Date.UTC(2026, 0, 1) / 1000;
  const dates = () => {
    const date = `${(second += secondsApart)} +0000`;
    return { GIT_AUTHOR_DATE: date, GIT_COMMITTER_DATE: date };
  };
  const project = await newProject(t, { dates });
  const { folder, git, outside, write } = project;
  const programs = join(outside, 'programs');
  write('../programs/gh', `#!/bin/sh\n${gh}\n`);
  chmodSync(join(programs, 'gh'), 0o755);
  const environment = {
    ...withoutRepository(process.env),
    PATH: `${programs}:${process.env.PATH}`,
  };
  return {
    ...project,
    save(path, content, message) {
      write(path, content);
      git('add', '--all');
      git('commit', '--quiet', '--message', message);
      return git('rev-parse', '--short=12', 'HEAD');
    },
    merge(branch, message, into = 'main') {
      git('switch', '--quiet', into);
      git('merge', '--quiet', '--no-ff', '--message', message, branch);
      git('push', '--quiet', 'origin', 'main');
    },
    ask: (place) => explain(place, { folder, environment }),
  };
}

const text = '**Why:** a phone slept.\n\n**Ideas weighed:**\n\n- a clock\n\n**Change:** much\n\n';

test('a line leads to its commit, its request and what repaired it, without GitHub', async (t) => {
  const { ask, git, merge, save } = await newHistory(t);
  git('switch', '--quiet', '--create', 'one');
  const first = save('a.txt', 'one\ntwo\n', 'feat(tools): write two lines\n\nOne is too few.');
  merge('one', `feat(tools): write lines (#7)\n\n${text}Closes: #3`);
  git('switch', '--quiet', '--create', 'two');
  save('a.txt', 'one\n2\n', `fix(tools): write a number\n\nIt was a word.\n\nFixes: ${first}`);
  merge('two', 'fix(tools): write a number (#8)\n\n**Why:** a word is no number.');

  const told = ask('a.txt:1');
  assert.match(
    told,
    /feat\(tools\): write two lines\nOne is too few\.\n\n#7 feat\(tools\): write lines\n/,
  );
  assert.match(told, /\nCloses: #3\n\nWhy: a phone slept\.\n\nIdeas weighed:\n- a clock\n/);
  assert.match(told, /Repaired later:\n\w+ \S+ fix\(tools\): write a number$/);
  assert.doesNotMatch(told, /much/);
  assert.match(ask(first), /^\w+ \S+ feat\(tools\): write two lines/);

  const [newest, oldest, ...more] = ask('a.txt:1-2').split('\n\n---\n\n');
  assert.match(newest, /#8 fix\(tools\): write a number\n\nWhy: a word is no number\.$/);
  assert.equal(oldest, told);
  assert.deepEqual(more, []);
});

test('a commit that only changed the form of the code is left out', async (t) => {
  const { ask, git, save } = await newHistory(t);
  save('a.txt', 'call(one)\n', 'feat(tools): call it');
  save('a.txt', 'call(one,)\n', 'style(tools): write commas');
  assert.match(ask('a.txt:1'), /style\(tools\): write commas/);
  save('.git-blame-ignore-revs', `${git('rev-parse', 'HEAD')}\n`, 'chore(tools): name the form');
  assert.match(ask('a.txt:1'), /feat\(tools\): call it/);
});

test('commits of the same second stand with the newest first', async (t) => {
  const { ask, git, save } = await newHistory(t, { secondsApart: 0 });
  const first = save('a.txt', 'one\ntwo\nthree\n', 'feat(tools): write words');
  save('a.txt', 'one\n2\nthree\n', `fix(tools): write a number\n\nFixes: ${first}`);
  save('a.txt', 'one\n2\n3\n', `fix(tools): write another\n\nFixes: ${first}`);
  git('push', '--quiet', 'origin', 'main');
  const titles = (told) => told.match(/(?<=^\w+ \S+ \w+\(tools\): ).+/gm);
  assert.deepEqual(titles(ask('a.txt:2-3')), ['write another', 'write a number']);
  git('switch', '--quiet', '--detach', 'HEAD^');
  assert.deepEqual(titles(ask(first)), ['write words', 'write another', 'write a number']);
});

test('a commit of a stacked request belongs to the nearest one', async (t) => {
  const { ask, git, merge, save } = await newHistory(t);
  git('switch', '--quiet', '--create', 'below');
  save('below.txt', 'below\n', 'feat(tools): write below');
  git('switch', '--quiet', '--create', 'above');
  save('above.txt', 'above\n', 'feat(tools): write above');
  git('switch', '--quiet', 'main');
  save('later.txt', 'later\n', 'feat(tools): write later');
  git('switch', '--quiet', 'above');
  git('merge', '--quiet', '--message', "Merge branch 'main' into above", 'main');
  merge('above', 'feat(tools): write above (#2)\n\n**Why:** above.', 'below');
  merge('below', 'feat(tools): write below (#1)\n\n**Why:** below.');
  assert.match(ask('above.txt:1'), /#2 .*\n\nWhy: above\.$/);
  assert.match(ask('below.txt:1'), /#1 .*\n\nWhy: below\.$/);
  assert.match(ask('later.txt:1'), /^\w+ \S+ feat\(tools\): write later$/);
});

test('a commit that is not on main yet says so', async (t) => {
  const { ask, git, save } = await newHistory(t);
  git('switch', '--quiet', '--create', 'new');
  save('a.txt', 'one\n', 'feat(tools): write a line');
  assert.match(ask('a.txt:1'), /write a line\n\nIt is not on main yet\.$/);
  git('push', '--quiet', 'origin', 'new:main');
  assert.match(ask('a.txt:1'), /write a line$/);
});

test('a request from before is read at GitHub, and a lost connection is no end', async (t) => {
  const old = 'Merge pull request #5 from someone/one\n\nfeat(tools): write lines';
  for (const [gh, expected] of [
    [
      "printf '**Why**\\r\\n\\r\\nan old reason\\r\\n'",
      /#5 feat\(tools\): write lines\n\nWhy: an old reason$/,
    ],
    [undefined, /#5 .*\nits text stands only at GitHub, and gh cannot read it: no such host$/],
  ]) {
    const { ask, git, merge, save } = await newHistory(t, { gh });
    git('switch', '--quiet', '--create', 'one');
    save('a.txt', 'one\n', 'feat(tools): write a line');
    merge('one', old);
    assert.match(ask('a.txt:1'), expected);
  }
});

test('says what it cannot answer', async (t) => {
  const { ask, write } = await newHistory(t);
  write('README.md', 'A project\nnot committed\n');
  assert.equal(ask('README.md:2'), 'Nobody has committed this yet.');
  assert.throws(() => ask('gone.txt:1'), /there is no file gone\.txt/);
  assert.throws(() => ask('README.md:9'), /has only 2 lines/);
  assert.throws(() => ask('nothing'), /no line and no commit\nusage: pnpm reason/);
});

test('reads the parts of a request in each form that is in use', () => {
  const ideas = '- **one.** Bold in a point\n\n**Two of them.** A bold sentence';
  for (const written of [
    `**Why:** so\n\n**Ideas weighed:**\n\n${ideas}\n\n**Checked, on Linux:** all`,
    `## Why\n\nso\n\n## Ideas weighed\n\n${ideas}\n\n## Checked`,
    `**Why**\n\nso\n\n**Ideas weighed**\n\n${ideas}\n\n**Known limits,** none`,
    `Part of #4\n\nso\n\n**Ideas weighed:** ${ideas}\n\n**Change**`,
  ]) {
    const { why, ideas: read } = readRequest(written);
    assert.deepEqual({ why, read }, { why: 'so', read: ideas }, written);
  }
  assert.deepEqual(readRequest('Closes #4, #5. Part of #6.\n\nso').plans, [
    'Closes #4, #5. Part of #6.',
  ]);
  assert.equal(readRequest('**Why**\n\nPart of #4. It was so.').why, 'Part of #4. It was so.');
});
