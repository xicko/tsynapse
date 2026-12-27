import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';

import { allEnd, newProject } from './testing/project.mjs';

const install = [{ name: 'install', commands: ['true'] }];
const good = { name: 'good', commands: ['true'] };

test('a clean tree on which every check passes is named in the last line', async (t) => {
  const project = await newProject(t);
  project.commit('notes.txt', 'new\n');
  const { passes, output, last } = await project.verify([install, [good]]);
  assert.equal(passes, true, output);
  assert.equal(last, `VERIFY PASSED for tree ${project.git('rev-parse', 'HEAD^{tree}')}: 3 checks`);
  for (const name of ['install', 'good', 'clean']) {
    assert.match(output, new RegExp(`^PASS +${name} `, 'm'));
  }
  assert.equal(project.git('status', '--porcelain'), '');
});

test('a check that fails is shown with its output, and the others still run', async (t) => {
  const project = await newProject(t);
  const speak = project.script('speak', 'console.log("the reason"); process.exit(3);');
  const bad = { name: 'bad', commands: [speak, 'touch never'] };
  const { passes, output, last } = await project.verify([install, [bad, good], [good]]);
  assert.equal(passes, false);
  assert.equal(last, 'VERIFY FAILED: bad');
  assert.match(output, /^FAIL +bad .*exit code 3$/m);
  assert.match(output, /\| the reason$/m);
  assert.equal(output.match(/^PASS +good/gm).length, 2);
  assert.equal(existsSync(join(project.folder, 'never')), false);
});

for (const [what, change, reason = /not committed:\n.*(generated|new)\.txt$/m] of [
  ['a changed file', (project) => project.write('generated.txt', 'edited\n')],
  ['a new file', (project) => project.write('new.txt', 'forgotten\n')],
  [
    'a staged file',
    (project) => {
      project.write('new.txt', 'staged\n');
      project.git('add', 'new.txt');
    },
  ],
  [
    'a source file that Git ignores',
    (project) => {
      project.commit('.gitignore', '*.log\n.verify/\nbuild/\n');
      project.write('build/new.txt', 'unseen\n');
    },
    /ignored by Git, so not in a merge:\n +build\/$/m,
  ],
  ...['skip-worktree', 'assume-unchanged'].map((mark) => [
    `a change that the mark ${mark} hides`,
    (project) => {
      project.git('update-index', `--${mark}`, 'generated.txt');
      project.write('generated.txt', 'edited\n');
    },
    /hidden from git status, .*:\n +generated\.txt$/m,
  ]),
  [
    'a new file that Git was told not to list',
    (project) => {
      project.git('config', 'status.showUntrackedFiles', 'no');
      project.write('new.txt', 'hidden\n');
    },
  ],
]) {
  test(`${what} stops the run before it starts`, async (t) => {
    const project = await newProject(t);
    change(project);
    const { passes, output, last } = await project.verify([install, [good]]);
    assert.equal(passes, false);
    assert.match(output, /^FAIL +clean /m);
    assert.match(output, reason);
    assert.equal(last, 'VERIFY FAILED: clean; without a result: install, good');
  });
}

test('pictures from pnpm look do not stop the run', async (t) => {
  const project = await newProject(t);
  project.commit('.gitignore', '*.log\n.verify/\n.look/\n');
  project.write('.look/devices-phone-dark.png', 'a picture');
  const { passes, output } = await project.verify([install, [good]]);
  assert.ok(passes, output);
});

for (const [what, command] of [
  ['rewrites a committed file', `console.log(); writeFileSync('generated.txt', 'newer');`],
  ['writes a file that is missing from the commit', `writeFileSync('generated-too.txt', 'new');`],
]) {
  test(`a generator that ${what} fails the run`, async (t) => {
    const project = await newProject(t);
    const generate = project.script(
      'generate',
      `import { writeFileSync } from 'node:fs'; ${command}`,
    );
    const stages = [install, [{ name: 'generated', commands: [generate] }]];
    const { passes, output, last } = await project.verify(stages);
    assert.equal(passes, false);
    assert.equal(last, 'VERIFY FAILED: clean');
    assert.match(output, /generated(-too)?\.txt/);
  });
}

for (const [what, commands] of [
  ['a commit', ['git rm --quiet generated.txt', 'git commit --quiet --message=moved']],
  ['another message for the same tree', ['git commit --quiet --amend --message=moved']],
]) {
  test(`${what} made while the checks run fails the run`, async (t) => {
    const project = await newProject(t);
    const { passes, output, last } = await project.verify([install, [{ name: 'mover', commands }]]);
    assert.equal(passes, false);
    assert.equal(last, 'VERIFY FAILED: clean');
    assert.match(output, /HEAD moved while the checks ran/);
  });
}

test('a folder that holds only the output of a tool does not stop the run', async (t) => {
  const project = await newProject(t);
  project.commit('.gitignore', '*.log\n.verify/\nnode_modules/\ndist/\n');
  project.write('packages/gone/node_modules/dependency/index.js', 'installed\n');
  project.write('deploy/dist/release.tar.gz', 'built\n');
  const { passes, output } = await project.verify([install, [good]]);
  assert.equal(passes, true, output);
});

test('nothing runs after a failed install', async (t) => {
  const project = await newProject(t);
  const broken = [{ name: 'install', commands: ['false'] }];
  const { passes, last } = await project.verify([broken, [good]]);
  assert.equal(passes, false);
  assert.equal(last, 'VERIFY FAILED: install; without a result: good');
});

test('a check that cannot run is a failure that says what is missing', async (t) => {
  const project = await newProject(t);
  const stages = [
    install,
    [
      { name: 'tool', commands: ['true'], needs: ['no-such-tool'] },
      { name: 'command', commands: ['no-such-command'] },
      good,
    ],
  ];
  const { passes, output, last } = await project.verify(stages);
  assert.equal(passes, false);
  assert.equal(last, 'VERIFY FAILED: tool, command');
  assert.match(output, /did not run: no-such-tool is not installed, or not on the PATH/);
  assert.match(output, /no-such-command: did not start/);
  assert.match(output, /^PASS +good/m);
});

test('a test that failed by chance is named', async (t) => {
  const project = await newProject(t);
  project.commit('.gitignore', '*.log\n.verify/\nserver/bin/\n');
  const lines = [
    'example.com/hub/server/internal/push.TestOnce: 2 runs, 1 failures',
    'example.com/hub/server/cmd/hub.TestTwice/a: b: 2 runs, 1 failures',
  ];
  const chance = ['server/bin/first.txt', 'server/bin/none.txt', 'server/bin/second.txt'];
  project.write('server/bin/first.txt', `${lines[0]}\n`);
  project.write('server/bin/second.txt', `${lines[1]}\n`);
  const lucky = { ...good, name: 'lucky', chance };
  const calm = { ...good, name: 'calm', chance: ['server/bin/none.txt'] };
  const { passes, output, last } = await project.verify([install, [lucky, calm]]);
  assert.equal(passes, true, output);
  assert.match(output, /failed by chance and passed alone: internal\/push\.TestOnce$/m);
  assert.match(
    last,
    /4 checks, failed by chance: internal\/push\.TestOnce, cmd\/hub\.TestTwice\/a: b$/,
  );
});

function failing(project, name, { times, says = 'too slow' }) {
  const runs = join(project.outside, `${name}.runs`);
  const command = project.script(
    name,
    `import { appendFileSync, existsSync, readFileSync } from 'node:fs';
     const before = existsSync('${runs}') ? readFileSync('${runs}', 'utf8').length : 0;
     appendFileSync('${runs}', '.');
     if (before < ${times}) { console.log('${says}'); process.exit(1); }`,
  );
  const check = { name, commands: [command], again: true };
  return { check, count: () => readFileSync(runs, 'utf8').length };
}

test('what failed beside others runs once more alone after everything else', async (t) => {
  const project = await newProject(t);
  const { check } = failing(project, 'hasty', { times: 1 });
  const { passes, output, last } = await project.verify([install, [check], [good]]);
  assert.equal(passes, true, output);
  const words = output.match(/^(PASS|AGAIN) +\w+/gm).map((line) => line.replace(/ +/, ' '));
  assert.deepEqual(words.slice(-4), ['AGAIN hasty', 'PASS good', 'PASS hasty', 'PASS clean']);
  assert.match(output, /^AGAIN +hasty .*exit code 1, runs again alone at the end$/m);
  assert.match(output, /\| too slow$/m);
  assert.match(output, /^PASS +hasty .* alone, after it failed beside others$/m);
  assert.match(last, /4 checks, failed beside others, passes alone: hasty$/);
});

test('what also fails alone is a failure, after one repeat', async (t) => {
  const project = await newProject(t);
  const { check, count } = failing(project, 'broken', { times: 9 });
  const { passes, output, last } = await project.verify([install, [check, good]]);
  assert.equal(passes, false);
  assert.equal(last, 'VERIFY FAILED: broken');
  assert.match(output, /^FAIL +broken .*also alone: .*exit code 1$/m);
  assert.equal(count(), 2);
});

test('a data race is a failure at once', async (t) => {
  const project = await newProject(t);
  const { check, count } = failing(project, 'racing', { times: 1, says: 'WARNING: DATA RACE' });
  const { last } = await project.verify([install, [check]]);
  assert.equal(last, 'VERIFY FAILED: racing');
  assert.equal(count(), 1);
});

test('an argument may hold spaces', async (t) => {
  const project = await newProject(t);
  const print = project.script('print', 'if (process.argv[2] !== "a b") process.exit(1);');
  const check = { name: 'spaces', commands: [[...print.split(' '), 'a b']] };
  assert.equal((await project.verify([install, [check]])).passes, true);
});

test('a check that a signal ended is a failure', async (t) => {
  const project = await newProject(t);
  const killed = project.script('killed', `process.kill(process.pid, 'SIGKILL');`);
  const { passes, output } = await project.verify([
    install,
    [{ name: 'killed', commands: [killed] }],
  ]);
  assert.equal(passes, false);
  assert.match(output, /^FAIL +killed .*ended by SIGKILL$/m);
});

test('a check that hangs is stopped with everything it started', async (t) => {
  const project = await newProject(t);
  const parent = project.script(
    'hang',
    `import { spawn } from 'node:child_process';
     import { writeFileSync } from 'node:fs';
     const stubborn = "process.on('SIGTERM', () => {}); setTimeout(() => {}, 60_000);";
     const children = [false, true].map((detached) =>
       spawn(process.execPath, ['--eval', stubborn], { detached, stdio: 'ignore' }),
     );
     const processes = [process, ...children].map(({ pid }) => pid);
     writeFileSync('${project.outside}/processes', processes.join(' '));`,
  );
  const hanging = { name: 'hanging', commands: [parent], minutes: 0.05 };
  const { passes, output } = await project.verify([install, [hanging]]);
  assert.equal(passes, false);
  assert.match(output, /did not finish within 0\.05 minutes/);
  const processes = readFileSync(join(project.outside, 'processes'), 'utf8').split(' ');
  await allEnd(processes.map(Number));
});

test('a process that a check leaves behind neither holds up the run nor stays', async (t) => {
  const project = await newProject(t);
  const parent = project.script(
    'leave',
    `import { spawn } from 'node:child_process';
     import { writeFileSync } from 'node:fs';
     const child = spawn('sleep', ['600'], { stdio: 'inherit' });
     writeFileSync('${project.outside}/left', String(child.pid));
     process.exit(0);`,
  );
  const { passes } = await project.verify([install, [{ name: 'leaving', commands: [parent] }]]);
  assert.equal(passes, true);
  await allEnd([Number(readFileSync(join(project.outside, 'left'), 'utf8'))]);
});

test('a check bound to a workflow runs only for a change in its paths', async (t) => {
  const project = await newProject(t);
  const stages = [install, [{ name: 'tools', commands: ['true'], workflow: 'tools.yml' }]];
  const untouched = await project.verify(stages);
  assert.equal(untouched.passes, true);
  assert.match(untouched.output, /^SKIP +tools +no change in the paths of tools\.yml/m);
  assert.match(untouched.last, /not needed: tools$/);

  const asked = await project.verify(stages, { all: true });
  assert.match(asked.output, /^PASS +tools/m);

  project.git('switch', '--quiet', '--create', 'change');
  project.git('mv', 'tools/saw.txt', 'saw.txt');
  project.commit('later.txt', 'more\n');
  const touched = await project.verify(stages);
  assert.match(touched.output, /^PASS +tools/m);
});

test('a workflow that cannot be read fails the run', async (t) => {
  const project = await newProject(t);
  const stages = [install, [{ name: 'lost', commands: ['true'], workflow: 'lost.yml' }]];
  const { passes, last } = await project.verify(stages);
  assert.equal(passes, false);
  assert.match(last, /^VERIFY FAILED: .*lost\.yml.*without a result: lost$/);
});

test('a branch without the newest commits of its base is not verified', async (t) => {
  const project = await newProject(t);
  project.git('switch', '--quiet', '--create', 'change');
  project.git('switch', '--quiet', 'main');
  project.commit('later.txt', 'more\n');
  const newest = project.git('rev-parse', 'HEAD');
  project.git('push', '--quiet', 'origin', 'main');
  project.git('switch', '--quiet', 'change');
  const behind = await project.verify([install, [good]]);
  assert.equal(behind.passes, false);
  assert.match(behind.output, /origin\/main has commits that are not in HEAD/);
  assert.match(behind.last, /^VERIFY FAILED: up-to-date; without a result: install, good$/);

  project.git('update-ref', 'refs/remotes/origin/main', `${newest}~1`);
  const unaware = await project.verify([install, [good]]);
  assert.equal(unaware.passes, false);
  assert.match(unaware.output, /origin\/main has moved\. Run git fetch origin/);

  project.git('fetch', '--quiet', 'origin');
  project.git('merge', '--quiet', 'origin/main');
  assert.equal((await project.verify([install, [good]])).passes, true);
});

test('a base that cannot be compared fails the run', async (t) => {
  const project = await newProject(t);
  const other = await project.verify([install, [good]], { base: 'origin/other' });
  assert.match(other.output, /origin\/other is not known here/);
  const local = await project.verify([install, [good]], { base: 'main' });
  assert.match(local.output, /main is not a branch of a remote/);
  project.git('remote', 'set-url', 'origin', join(project.outside, 'gone.git'));
  const unreachable = await project.verify([install, [good]]);
  assert.match(unreachable.last, /^VERIFY FAILED: .*gone\.git/);
  assert.deepEqual(
    [other, local, unreachable].filter(({ passes }) => passes),
    [],
  );
});
