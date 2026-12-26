import assert from 'node:assert/strict';
import { chmodSync, cpSync, existsSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

import { newProject } from '../verify/testing/project.mjs';
import { readOptions } from './cli.mjs';
import { depthFor } from './depth.mjs';
import { mergeRequest } from './run.mjs';

const standIn = fileURLToPath(new URL('testing/gh.mjs', import.meta.url));
const scripts = fileURLToPath(new URL('..', import.meta.url));
const copied = ['check-commit.mjs', 'check-private.mjs', 'private'];
const passing = "console.log('QUICK CHECK PASSED for tree abc: 2 checks');\n";

async function newRequest(t, { path = 'server/new.go', content = 'new\n', ...more } = {}) {
  const project = await newProject(t);
  const { git, folder, outside } = project;
  const check = more.check ?? passing;
  project.write('scripts/verify.mjs', check.replaceAll('OUTSIDE', outside));
  for (const name of copied) {
    cpSync(join(scripts, name), join(folder, 'scripts', name), { recursive: true });
  }
  project.write('../config/private-words.txt', 'Rumpelstiltskin\n');
  project.commit('.gitignore', '*.log\n.worktrees/\n');
  git('push', '--quiet', 'origin', 'main');
  git('switch', '--quiet', '--create', 'change');
  project.commit(path, content.replaceAll('OUTSIDE', outside));
  if (path.startsWith('hooks/')) {
    chmodSync(join(folder, path), 0o755);
    git('commit', '--quiet', '--all', '--message', 'test(tools): let it run');
  }
  const head = git('rev-parse', 'HEAD');
  git('push', '--quiet', 'origin', 'HEAD:refs/pull/7/head');
  git('switch', '--quiet', 'main');
  const elsewhere = join(outside, 'elsewhere');
  git('clone', '--quiet', '--branch', 'main', join(outside, 'origin.git'), elsewhere);
  git('-C', elsewhere, 'config', 'user.name', 'Somebody');
  git('-C', elsewhere, 'config', 'user.email', 'somebody@example.com');

  const file = join(outside, 'request.json');
  const request = {
    ...{
      author: { is_bot: false },
      baseRefName: 'main',
      body: '**Why:** so\r\n\r\n**Not checked:** a Mac\r\n\r\nCloses: #3',
    },
    ...{
      headRefName: 'change',
      headRefOid: head,
      isCrossRepository: false,
      isDraft: false,
      mergeCommit: null,
      number: 7,
      state: 'OPEN',
    },
    ...{ title: 'feat(server): add something', elsewhere, silent: 0 },
    ...more.request,
  };
  writeFileSync(file, JSON.stringify(request));
  const programs = join(outside, 'programs');
  project.write(
    '../programs/gh',
    `#!/bin/sh\nexec "${process.execPath}" "${standIn}" "${file}" "$@"\n`,
  );
  chmodSync(join(programs, 'gh'), 0o755);

  return {
    ...project,
    elsewhere,
    head,
    place: join(folder, '.worktrees', 'merge'),
    asked: () => readFileSync(`${file}.asked`, 'utf8').trim().split('\n'),
    mainNow: () => git('ls-remote', 'origin', 'refs/heads/main').split('\t')[0],
    async merge(options = {}) {
      let output = '';
      const passes = await mergeRequest({
        ...{ number: 7, folder, port: project.ports[0], between: 1 },
        environment: {
          ...process.env,
          PATH: `${programs}:${process.env.PATH}`,
          XDG_CONFIG_HOME: join(outside, more.config ?? 'config'),
        },
        write: (text) => (output += text),
        ...options,
      });
      return { passes, output, last: output.trimEnd().split('\n').at(-1) };
    },
  };
}

test('a request that passes is merged as the tree that was checked', async (t) => {
  const request = await newRequest(t);
  const { passes, output, last } = await request.merge();
  assert.equal(passes, true, output);
  assert.match(last, /^#7 is merged as \w{8}\. QUICK CHECK PASSED for tree abc: 2 checks$/);
  request.git('fetch', '--quiet', 'origin');
  assert.equal(request.git('show', 'origin/main:server/new.go'), 'new');
  assert.match(request.asked().join('\n'), new RegExp(`statuses/${request.head} .*context=gate`));
  assert.match(output, /^the branch change is removed here$/m);
  assert.equal(request.git('branch', '--list', 'change'), '');
});

test('the text of the request goes into Git, and that of a robot stays out', async (t) => {
  const messageOf = async (more) => {
    const request = await newRequest(t, { request: more });
    const { passes, output } = await request.merge();
    assert.equal(passes, true, output);
    request.git('fetch', '--quiet', 'origin');
    return request.git('log', '-1', '--format=%B%(trailers:key=Closes,valueonly)', 'origin/main');
  };
  assert.equal(
    await messageOf({}),
    'feat(server): add something (#7)\n\n**Why:** so\n\n**Not checked:** a Mac\n\nCloses: #3\n#3',
  );
  assert.equal(
    await messageOf({ author: { is_bot: true }, body: 'Pages of release notes' }),
    'feat(server): add something (#7)',
  );
});

test('the check sees the change joined with the newest main', async (t) => {
  const check = `import { existsSync } from 'node:fs';
    console.log(existsSync('server/new.go') && existsSync('later.txt') ? 'both' : 'one');`;
  const request = await newRequest(t, { check });
  request.commit('later.txt', 'later\n');
  request.git('push', '--quiet', 'origin', 'main');
  const { output, last } = await request.merge({ onlyCheck: true });
  assert.equal(last, '#7 may be merged. both', output);
  assert.notEqual(request.git('branch', '--list', 'change'), '');
});

test('a request that fails the check is not merged, and the next one finds a clean place', async (t) => {
  const check = `import { writeFileSync } from 'node:fs';
    writeFileSync('generated.txt', 'left over'); writeFileSync('new.txt', 'left over');
    console.log('QUICK CHECK FAILED: server-lint'); process.exit(1);`;
  const request = await newRequest(t, { check });
  const before = request.mainNow();
  for (let time = 0; time < 2; time += 1) {
    const { passes, last } = await request.merge();
    assert.equal(passes, false);
    assert.equal(last, '#7 is not merged: QUICK CHECK FAILED: server-lint');
  }
  assert.equal(request.mainNow(), before);
  assert.equal(existsSync(join(request.folder, 'new.txt')), false);
  assert.equal(request.git('status', '--porcelain'), '');
});

test('the check begins again when main moves meanwhile', async (t) => {
  const check = `import { execFileSync } from 'node:child_process';
    import { appendFileSync, readFileSync, writeFileSync } from 'node:fs';
    appendFileSync('OUTSIDE/runs', 'x');
    if (readFileSync('OUTSIDE/runs', 'utf8') === 'x') {
      const git = (...rest) => execFileSync('git', ['-C', 'OUTSIDE/elsewhere', ...rest]);
      writeFileSync('OUTSIDE/elsewhere/moved.txt', 'moved');
      git('add', '--all'); git('commit', '--quiet', '--message', 'moved');
      git('push', '--quiet', 'origin', 'HEAD:main');
    }
    console.log('passed');`;
  const request = await newRequest(t, { check });
  const { passes, output } = await request.merge();
  assert.equal(passes, true, output);
  assert.match(output, /main has moved while the check ran, so it begins again/);
  assert.equal(readFileSync(join(request.outside, 'runs'), 'utf8'), 'xx');
});

for (const [what, more, reason] of [
  ['a draft', { isDraft: true }, /it is a draft\n$/],
  ['a merged request', { state: 'MERGED' }, /it is merged\n$/],
  ['a stacked request', { baseRefName: 'feat/below' }, /it goes into feat\/below\. Merge/],
  ['a text that leaves out what nobody tried', { body: '**Why:**' }, /add a part "Not checked"/i],
  ['a text without a reason', { body: '**Not checked:** a Mac' }, /does not say why\. Add a part/],
  [
    'a private word in the text',
    { body: '**Why:** for Rumpelstiltskin\n\n**Not checked:** all' },
    /its text holds something private\.\nthe text:2: a private word, line 1 of the list/,
  ],
  [
    'a private address in an issue that it names',
    { issue: ['Seen by some', 'body.org'].join('one@some') },
    /#3, which it names, holds something private\.\nthe text:2: a mail address\. Write me@/,
  ],
  ['a title without a scope', { title: 'Add something' }, /expected "type\(scope\)/],
  ['a head that nobody pushed', { headRefOid: 'other' }, /new commits just now/],
]) {
  test(`${what} is not merged`, async (t) => {
    const request = await newRequest(t, { request: more });
    const before = request.mainNow();
    const { passes, output } = await request.merge();
    assert.equal(passes, false);
    assert.match(output, reason);
    assert.doesNotMatch(output, /Rumpel|somebody\.org/i);
    assert.equal(request.mainNow(), before);
  });
}

test('a missing list of private words is said and stops nothing', async (t) => {
  const request = await newRequest(t, { config: 'empty' });
  const { passes, output } = await request.merge();
  assert.equal(passes, true, output);
  assert.equal(output.match(/There is no ~\/\.config\/private-words\.txt here/g).length, 1);
});

test('a draft may be tried without a merge', async (t) => {
  const request = await newRequest(t, { request: { isDraft: true } });
  const before = request.mainNow();
  const { passes, last } = await request.merge({ onlyCheck: true });
  assert.equal(passes, true, last);
  assert.equal(request.mainNow(), before);
});

for (const isCrossRepository of [true, undefined]) {
  test(`a request from outside (${isCrossRepository}) runs nothing here, also only to check`, async (t) => {
    const check = "import { writeFileSync } from 'node:fs'; writeFileSync('OUTSIDE/ran', '');";
    const request = await newRequest(t, { check, request: { isCrossRepository } });
    for (const onlyCheck of [false, true]) {
      const { passes, last } = await request.merge({ onlyCheck });
      assert.equal(passes, false);
      assert.match(
        last,
        /it comes from outside, and the check would run its code with your rights/,
      );
    }
    assert.equal(existsSync(request.place), false);
    assert.equal(existsSync(join(request.outside, 'ran')), false);
  });
}

test('a hook that a change brings does not run', async (t) => {
  const content = '#!/bin/sh\ntouch OUTSIDE/hooked\n';
  const request = await newRequest(t, { path: 'hooks/post-checkout', content });
  request.git('config', 'core.hooksPath', 'hooks');
  for (const time of ['with a new place', 'with the same place']) {
    const { passes, output } = await request.merge({ onlyCheck: true });
    assert.equal(passes, true, output);
    assert.equal(existsSync(join(request.outside, 'hooked')), false, time);
  }
});

test('a conflict names the files and what to do', async (t) => {
  const request = await newRequest(t, { path: 'generated.txt', content: 'theirs\n' });
  request.commit('generated.txt', 'ours\n');
  request.git('push', '--quiet', 'origin', 'main');
  const { passes, last } = await request.merge();
  assert.equal(passes, false);
  assert.match(last, /it conflicts with main in generated\.txt\. Merge origin\/main into/);
});

test('a lost connection to GitHub is tried again, and a lost answer is no second merge', async (t) => {
  const request = await newRequest(t, { request: { silent: 2, losesAnswer: true } });
  const { passes, output } = await request.merge();
  assert.equal(passes, true, output);
  assert.equal(request.asked().filter((line) => line.startsWith('pr merge')).length, 2);
  request.git('fetch', '--quiet', 'origin');
  assert.equal(request.git('rev-list', '--count', '--merges', 'origin/main'), '1');
});

test('only words, tests and styles are content with the static part', () => {
  const words = ['docs/setup.md', 'docs/pictures/files-dark.webp', 'README.md'];
  const tests = ['server/internal/push/push_test.go', 'apps/mobile/src/app.test.tsx'];
  assert.equal(depthFor([...words, ...tests, 'apps/mobile/src/reader.css']), 'static');
  assert.equal(depthFor([...words, 'apps/mobile/src/app.tsx']), 'quick');
  assert.equal(depthFor(['server/internal/push/queries.sql']), 'quick');
  assert.equal(
    depthFor(['apps/mobile/modules/tsynapse-native/android/src/test/java/expo/AnyTest.kt']),
    'quick',
  );
});

test('the depth can be chosen by hand', () => {
  assert.deepEqual(readOptions(['#12', '--static']), {
    ...{ number: 12, depth: 'static', onlyCheck: false },
  });
  assert.throws(() => readOptions([]), /name one pull request/);
  assert.throws(() => readOptions(['1', '--static', '--quick']), /exclude each other/);
});
