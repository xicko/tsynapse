import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { parse } from 'yaml';

import { plan } from './plan.mjs';
import { matching, readWorkflow, startsFor, workflowFolder } from './workflows.mjs';

const root = fileURLToPath(new URL('../..', import.meta.url));
const systems = { darwin: 'macOS', linux: 'Linux' };
const onlyInActions = {
  'node scripts/check-commit.mjs --title ': 'only GitHub knows the title',
  'sudo apt-get ': 'prepares an empty computer',
  'rustup toolchain install ': 'prepares an empty computer',
  'make -C server database': 'prepares an empty computer',
};
const onlyHere = {
  'pnpm check:packages': 'loads the whole history of every package on an empty computer',
  'pnpm --filter @tsynapse/mobile check:hermes': 'an empty computer builds Hermes each time',
  'pnpm --filter @tsynapse/mobile check:states':
    'opens pages 1,200 times, too much for two processors',
};
const preparing = [
  'actions/cache/restore',
  'actions/cache/save',
  'actions/checkout',
  'actions/setup-go',
  'actions/setup-java',
  'actions/setup-node',
  'pnpm/action-setup',
  'swatinem/rust-cache',
];

const names = readdirSync(join(root, workflowFolder));
const workflows = await Promise.all(names.map((name) => readWorkflow(root, name)));

function stepsOf(job) {
  return job.steps.flatMap((step) => {
    if (!step.uses?.startsWith('./')) return [step];
    return parse(readFileSync(join(root, step.uses, 'action.yml'), 'utf8')).runs.steps;
  });
}

function rowsOf(job) {
  return job.strategy?.matrix.include ?? [{}];
}

function fill(text, row) {
  const values = {
    'github.base_ref': 'main',
    'github.event.pull_request.head.sha': 'HEAD',
    ...Object.fromEntries(Object.entries(row).map(([name, value]) => [`matrix.${name}`, value])),
  };
  return text.replaceAll(/\$\{\{ ([\w.]+) \}\}/g, (_, name) => {
    assert.ok(name in values, `the test does not know ${name}`);
    return values[name];
  });
}

function split(command) {
  const [, tasks] = /^pnpm turbo run (.+)$/.exec(command) ?? [];
  return tasks ? tasks.split(' ').map((task) => `pnpm turbo run ${task}`) : [command];
}

function commandsOfStep(step, folder, row) {
  return fill(step.run, row)
    .replaceAll('"', '')
    .trim()
    .split('\n')
    .map((line) => line.trim())
    .map((line) => {
      if (!folder) return line;
      assert.match(line, /^make /, `the test only knows make in ${folder}`);
      return line.replace('make', `make -C ${folder}`);
    });
}

function commandsInActions(system) {
  return workflows.flatMap(({ defaults, jobs }) =>
    Object.values(jobs).flatMap((job) =>
      rowsOf(job)
        .filter((row) => row.system === undefined || row.system === system)
        .flatMap((row) =>
          stepsOf(job)
            .filter((step) => step.run)
            .flatMap((step) => {
              const folder = step['working-directory'] ?? defaults?.run?.['working-directory'];
              return commandsOfStep(step, folder, row).flatMap(split);
            }),
        ),
    ),
  );
}

const isExcused = (command) =>
  Object.keys(onlyInActions).some((start) => command.startsWith(start));
const unique = (commands) => [...new Set(commands)].sort();
const checksOn = (platform) => plan({ base: 'origin/main', platform }).flat();

for (const [platform, system] of Object.entries(systems)) {
  test(`pnpm verify runs the commands of every workflow on ${system}`, () => {
    const here = checksOn(platform)
      .flatMap(({ commands }) => commands.flatMap(split))
      .filter((command) => !(command in onlyHere));
    const there = commandsInActions(system).filter((command) => !isExcused(command));
    assert.deepEqual(unique(here), unique(there));
  });
}

test('an excused command is still in a workflow', () => {
  const there = Object.values(systems).flatMap(commandsInActions);
  for (const start of Object.keys(onlyInActions)) {
    assert.ok(
      there.some((command) => command.startsWith(start)),
      start,
    );
  }
});

test('a command that is left to own computers is in the plan and in no workflow', () => {
  for (const [platform, system] of Object.entries(systems)) {
    const here = checksOn(platform).flatMap(({ commands }) => commands);
    for (const command of Object.keys(onlyHere)) {
      assert.ok(here.includes(command), command);
      assert.ok(!commandsInActions(system).includes(command), command);
    }
  }
});

test('a workflow uses other actions only to prepare the computer', () => {
  const used = workflows.flatMap(({ jobs }) =>
    Object.values(jobs)
      .flatMap(stepsOf)
      .flatMap(({ uses }) => uses?.split('@')[0] ?? []),
  );
  assert.deepEqual(unique(used), preparing);
});

test('only Windows is left to the workflows', () => {
  const inMatrix = workflows
    .flatMap(({ jobs }) => Object.values(jobs).flatMap(rowsOf))
    .flatMap(({ system }) => system ?? []);
  assert.deepEqual(unique(inMatrix), unique([...Object.values(systems), 'Windows']));
});

test('a check that is not always needed starts for the files of its workflow', async () => {
  const bound = checksOn('darwin').filter(({ workflow }) => workflow);
  const neededFor = async (file) => {
    const needed = await Promise.all(
      bound.map(async ({ name, workflow }) => (await startsFor(root, workflow, [file])) && name),
    );
    return needed.filter(Boolean);
  };
  const module = 'apps/mobile/modules/tsynapse-native/android/src/main/java/expo/Any.kt';
  assert.deepEqual(await neededFor('apps/desktop/src-tauri/src/lib.rs'), ['desktop']);
  assert.deepEqual(await neededFor('apps/desktop/src-tauri/.cargo/config.toml'), ['desktop']);
  assert.deepEqual(await neededFor('server/internal/node/node.go'), ['desktop']);
  assert.deepEqual(await neededFor(module), ['android']);
  assert.deepEqual(await neededFor('.github/workflows/android.yml'), ['android']);
  assert.deepEqual(await neededFor('pnpm-lock.yaml'), ['desktop', 'android']);
  assert.deepEqual(await neededFor('server/internal/programs/install.ps1'), ['powershell']);
  assert.deepEqual(await neededFor('docs/decisions.md'), []);
  assert.deepEqual(await neededFor('apps/mobile/src/app.test.tsx'), []);
});

test('path filters mean what GitHub means', () => {
  const files = ['a.js', 'docs/a.js', 'docs/.hidden/b.js', 'docsa.js', 'src/a+b.js'];
  assert.deepEqual(matching(['docs/**'], files), ['docs/a.js', 'docs/.hidden/b.js']);
  assert.deepEqual(matching(['*.js'], files), ['a.js', 'docsa.js']);
  assert.deepEqual(matching(['**/*.js'], files), files);
  assert.deepEqual(matching(['docs/*'], files), ['docs/a.js']);
  assert.deepEqual(matching(['a.js', 'docs/a.js'], files), ['a.js', 'docs/a.js']);
  assert.throws(() => matching(['!docs/**'], files), /not supported/);
});
