import { mkdir, rm } from 'node:fs/promises';
import { join } from 'node:path';

import { runCommands } from './command.mjs';
import { openGuard } from './guard.mjs';
import { conclude, openReport } from './report.mjs';
import { openRepository } from './repository.mjs';
import { capacityOf, runStage } from './schedule.mjs';
import { checkEnvironment, findMissing } from './tools.mjs';
import { turnPort } from './turn.mjs';

const shownFiles = 20;
const showing = 'git update-index --no-skip-worktree --no-assume-unchanged <file>';

function describeFiles(files) {
  const rest = files.length - shownFiles;
  return [...files.slice(0, shownFiles), ...(rest > 0 ? [`and ${rest} more`] : [])];
}

function interruption(signal) {
  return new Promise((_, reject) => {
    const stop = () => reject(new Error(signal.reason));
    if (signal.aborted) stop();
    signal.addEventListener('abort', stop, { once: true });
  });
}

async function isUnclean(repository, report) {
  const findings = {
    'not committed:': await repository.uncommitted(),
    'ignored by Git, so not in a merge:': await repository.ignoredSources(),
    [`hidden from git status, undo it with ${showing}:`]: await repository.hidden(),
  };
  const reasons = Object.entries(findings).flatMap(([reason, files]) =>
    files.length > 0 ? [reason, ...describeFiles(files)] : [],
  );
  if (reasons.length > 0) await report.fail('clean', reasons);
  return reasons.length > 0;
}

async function choose(stages, { folder, all, changed, environment, report }) {
  const { startsFor } = await import('./workflows.mjs');
  const isNeeded = async ({ workflow }) =>
    all || !workflow || (await startsFor(folder, workflow, changed));
  const chosen = [];
  for (const stage of stages) {
    const kept = [];
    for (const check of stage) {
      if (!(await isNeeded(check))) {
        report.skip(check.name, `no change in the paths of ${check.workflow}, --all runs it`);
        continue;
      }
      const missing = await findMissing(check.needs ?? [], environment);
      if (missing.length > 0) await report.fail(check.name, [`did not run: ${missing.join(', ')}`]);
      else kept.push(check);
    }
    chosen.push(kept);
  }
  return chosen;
}

async function perform(options, { report, environment, guard }) {
  const { folder, base, all, stages, capacity, signal } = options;
  const repository = openRepository(folder, environment);
  if (await isUnclean(repository, report)) return;
  await guard.ready;
  if (await isUnclean(repository, report)) return;

  const commit = await repository.commit();
  const tree = await repository.tree();
  report.say(`tree ${tree} against ${base}`);
  const stale = await repository.findStale(base);
  if (stale) return void (await report.fail('up-to-date', [stale]));

  const logs = join(folder, '.verify');
  await rm(logs, { recursive: true, force: true });
  await mkdir(logs);
  const start = async (check) => {
    const began = performance.now();
    const log = join(logs, `${check.name}.log`);
    const problem = await runCommands(check, { log, folder, environment, guard, signal });
    const took = performance.now() - began;
    if (problem) await report.fail(check.name, [problem], { took, log });
    else report.pass(check.name, took);
  };

  const [first, ...others] = stages;
  await runStage(first, { capacity, start });
  if (report.results.failed.length > 0) return;
  const changed = await repository.changedSince(base);
  const chosen = await choose(others, { folder, all, changed, environment, report });
  for (const stage of chosen) await runStage(stage, { capacity, start });

  if (await isUnclean(repository, report)) return;
  if ((await repository.commit()) !== commit) {
    return void (await report.fail('clean', ['HEAD moved while the checks ran']));
  }
  report.pass('clean', 0);
  return tree;
}

export async function verify({ port = turnPort, capacity = capacityOf(), ...given }) {
  const options = { environment: process.env, ...given, capacity };
  const report = openReport(options.write);
  const environment = checkEnvironment(options.environment);
  const lost = new AbortController();
  const signal = AbortSignal.any([options.signal, lost.signal]);
  const guard = openGuard({
    port,
    folder: options.folder,
    onWait: ({ folder, pid }) => report.say(`waiting for the run in ${folder}, process ${pid}`),
    onLost: () => lost.abort('the guard of this run ended'),
  });
  let tree;
  let problem;
  try {
    const run = perform({ ...options, signal }, { report, environment, guard });
    tree = await Promise.race([run, interruption(signal)]);
  } catch (error) {
    problem = error.message.replaceAll(/\s+/g, ' ');
  }
  report.close();
  await guard.close();
  const { passes, line } = conclude(report.results, { stages: options.stages, tree, problem });
  options.write(`${line}\n`);
  return passes;
}
