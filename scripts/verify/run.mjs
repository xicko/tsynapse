import { readFile, rm } from 'node:fs/promises';
import { join } from 'node:path';

import { markAsCache } from '../mark-cache.mjs';
import { readChanceFailures } from './chance.mjs';
import { runCommands } from './command.mjs';
import { openGuard } from './guard.mjs';
import { choosePartsFor } from './quick.mjs';
import { conclude, openReport } from './report.mjs';
import { openRepository } from './repository.mjs';
import { capacityOf, runStage } from './schedule.mjs';
import { checkEnvironment, findMissing } from './tools.mjs';
import { buildPort, placesOf, takeTurn } from './turn.mjs';

const shownFiles = 20;
const showing = 'git update-index --no-skip-worktree --no-assume-unchanged <file>';
const neverByChance = 'WARNING: DATA RACE';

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

async function chooseByWorkflow(changed, { folder, all }) {
  const { startsFor } = await import('./workflows.mjs');
  return async (check) => {
    const { workflow } = check;
    if (all || !workflow || (await startsFor(folder, workflow, changed))) return { check };
    return { reason: `no change in the paths of ${workflow}, --all runs it` };
  };
}

async function choose(stages, { select, environment, report }) {
  const chosen = [];
  for (const stage of stages) {
    const kept = [];
    for (const planned of stage) {
      const { check, reason, isUntouched } = await select(planned);
      if (!check) {
        report.skip(planned.name, reason, isUntouched);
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

async function perform(options, { report, environment, guard, sayWait }) {
  const { folder, base, quick, onlyStatic, stages, capacity, signal } = options;
  const holder = { folder, pid: process.pid };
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
  markAsCache(logs);
  const run = async (check, log) => {
    const leave =
      check.heavy && (await takeTurn({ ports: [options.buildPort], holder, onWait: sayWait }));
    const began = performance.now();
    try {
      const problem = await runCommands(check, { log, folder, environment, guard, signal });
      return { problem, log, took: performance.now() - began };
    } finally {
      if (leave) leave();
    }
  };
  const failedOnce = [];
  const start = async (check) => {
    const { problem, log, took } = await run(check, join(logs, `${check.name}.log`));
    if (!problem) return report.pass(check.name, took, await readChanceFailures(check, folder));
    const isOpen = check.again && !(await readFile(log, 'utf8')).includes(neverByChance);
    if (isOpen) failedOnce.push(check);
    await (isOpen ? report.failOnce : report.fail)(check.name, [problem], { took, log });
  };
  const repeat = async (check) => {
    const again = { ...check, heavy: true };
    const { problem, log, took } = await run(again, join(logs, `${check.name}-alone.log`));
    if (problem) return report.fail(check.name, [`also alone: ${problem}`], { took, log });
    report.passAlone(check.name, took, await readChanceFailures(check, folder));
  };

  const [first, ...others] = stages;
  await runStage(first, { capacity, start });
  if (report.results.failed.length > 0) return;
  const changed = await repository.changedSince(base);
  const newPrograms =
    changed.includes('package.json') && !(await repository.onlyScriptsChanged(base));
  const newImports = quick && (await repository.importsChanged(base));
  const select = quick
    ? choosePartsFor(changed, { root: folder, base, onlyStatic, newPrograms, newImports })
    : await chooseByWorkflow(changed, options);
  const chosen = await choose(others, { select, environment, report });
  for (const stage of chosen) await runStage(stage, { capacity, start });
  for (const check of failedOnce) await repeat(check);

  if (await isUnclean(repository, report)) return;
  if ((await repository.commit()) !== commit) {
    return void (await report.fail('clean', ['HEAD moved while the checks ran']));
  }
  report.pass('clean', 0);
  return tree;
}

const defaults = {
  buildPort,
  capacity: capacityOf(),
  environment: process.env,
  ports: placesOf(capacityOf()),
};

export async function verify(given) {
  const options = { ...defaults, ...given };
  const report = openReport(options.write);
  const sayWait = ({ folder, pid }) =>
    report.say(`waiting for the run in ${folder}, process ${pid}`);
  const environment = checkEnvironment(options.environment);
  const lost = new AbortController();
  const signal = AbortSignal.any([options.signal, lost.signal]);
  const guard = openGuard({
    ports: options.ports,
    alone: !options.quick,
    folder: options.folder,
    onWait: sayWait,
    onLost: () => lost.abort('the guard of this run ended'),
  });
  let tree;
  let problem;
  try {
    const run = perform({ ...options, signal }, { report, environment, guard, sayWait });
    tree = await Promise.race([run, interruption(signal)]);
  } catch (error) {
    problem = error.message.replaceAll(/\s+/g, ' ');
  }
  report.close();
  await guard.close();
  const { passes, line } = conclude(report.results, { ...options, tree, problem });
  options.write(`${line}\n`);
  return passes;
}
