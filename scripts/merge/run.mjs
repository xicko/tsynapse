import { execFile, spawn } from 'node:child_process';
import { join } from 'node:path';

import { withoutRepository } from '../verify/tools.mjs';
import { takeTurn } from '../verify/turn.mjs';
import { depthFor } from './depth.mjs';
import { openGitHub } from './github.mjs';
import { openPlace } from './place.mjs';

const rounds = 3;
const namedIssues = /\b(?:closes|fixes|resolves|refs|part of):? #\d+(?:,? (?:and )?#\d+)*/gi;

function check({ folder, depth, environment, write }) {
  const given = ['scripts/verify.mjs', `--${depth}`];
  return new Promise((resolve) => {
    const child = spawn(process.execPath, given, {
      cwd: folder,
      env: environment,
      stdio: ['ignore', 'pipe', 'inherit'],
    });
    let output = '';
    child.stdout.on('data', (text) => {
      output += text;
      write(String(text));
    });
    child.once('close', (code) =>
      resolve({ passes: code === 0, line: output.trimEnd().split('\n').at(-1) }),
    );
  });
}

function lookForPrivateWords(name, text, { folder, environment, write }) {
  const program = join(folder, 'scripts', 'check-private.mjs');
  return new Promise((resolve) => {
    const options = { cwd: folder, env: environment };
    const child = execFile(process.execPath, [program, '-'], options, (error, _, said) => {
      if (error) return resolve(`${name} holds something private.\n${said.trim()}`);
      write(said);
      resolve();
    });
    child.stdin.end(text);
  });
}

async function findPrivateWords({ author, body, title }, gitHub, options) {
  if (author.is_bot) return undefined;
  const problem = await lookForPrivateWords('its text', `${title}\n${body}`, options);
  if (problem) return problem;
  const quiet = { ...options, write: () => undefined };
  const numbers = [...body.matchAll(namedIssues)].flatMap(([text]) => text.match(/\d+/g));
  for (const number of new Set(numbers)) {
    const text = await gitHub.readIssue(number);
    const found = await lookForPrivateWords(`#${number}, which it names,`, text, quiet);
    if (found) return found;
  }
}

function findProblemOfTitle(title, { folder, environment }) {
  const program = join(folder, 'scripts', 'check-commit.mjs');
  return new Promise((resolve) => {
    const given = [program, '--title', title];
    execFile(process.execPath, given, { env: environment }, (error, _, problem) =>
      resolve(error && `its title is wrong: ${problem.trim()}`),
    );
  });
}

async function findProblem(request, { onlyCheck, ...options }) {
  const { author, baseRefName, body, isCrossRepository, isDraft, state, title } = request;
  if (state !== 'OPEN') return `it is ${state.toLowerCase()}`;
  if (isCrossRepository !== false) {
    return 'it comes from outside, and the check would run its code with your rights. Read it, then bring it into a branch of this repository';
  }
  if (isDraft && !onlyCheck) return 'it is a draft';
  if (baseRefName !== 'main') {
    return `it goes into ${baseRefName}. Merge the one below first, then this one goes into main`;
  }
  if (!author.is_bot && !/not checked/i.test(body)) {
    return 'its text does not say what is not checked. Add a part "Not checked", also when it is short';
  }
  if (!author.is_bot && !/^(#+ |\*\*)why\b/im.test(body)) {
    return 'its text does not say why. Add a part "**Why:**" with one or two sentences. It goes into Git, and the code has no comments that could say it';
  }
  return findProblemOfTitle(title, options);
}

function messageOf({ author, body, number, title }) {
  return {
    subject: `${title} (#${number})`,
    body: author.is_bot ? '' : body.replaceAll('\r\n', '\n').trim(),
  };
}

async function perform({ number, depth, onlyCheck, write }, { place, gitHub, options }) {
  for (let round = 1; ; round += 1) {
    const request = await gitHub.read(number);
    const problem =
      (await findProblem(request, { ...options, onlyCheck })) ??
      (round === 1 ? await findPrivateWords(request, gitHub, options) : undefined);
    if (problem) throw new Error(problem);
    const { main, head, tree, changed } = await place.prepare(number);
    if (head !== request.headRefOid) throw new Error('it got new commits just now. Start again');

    const wanted = depth ?? depthFor(changed);
    write(`#${number} ${request.title}, joined with main ${main.slice(0, 8)}\n`);
    const { passes, line } = await check({ ...options, folder: place.folder, depth: wanted });
    if (!passes) throw new Error(line);
    if (onlyCheck) return `#${number} may be merged. ${line}`;

    if (!(await place.isNewest(main))) {
      if (round === rounds) throw new Error(`main moved ${rounds} times while the check ran`);
      write('main has moved while the check ran, so it begins again\n');
      continue;
    }
    await gitHub.note(head, line);
    const commit = await gitHub.merge(number, head, messageOf(request));
    if ((await place.treeOf(commit)) !== tree) {
      throw new Error(
        `it is merged as ${commit.slice(0, 8)}, but main moved in the last moment, so nobody checked this tree. Run pnpm verify --all on main`,
      );
    }
    const removed = await place
      .removeBranch(request.headRefName, commit)
      .catch(({ message }) => `the branch ${request.headRefName} stays here: ${message}`);
    if (removed) write(`${removed}\n`);
    return `#${number} is merged as ${commit.slice(0, 8)}. ${line}`;
  }
}

export async function mergeRequest({ folder, port, between, ...given }) {
  const environment = withoutRepository(given.environment);
  const { number, write } = given;
  const options = { folder, environment, write };
  let leave;
  try {
    const place = await openPlace(options);
    leave = await takeTurn({
      ports: [port],
      holder: { folder: `${folder} for #${number}`, pid: process.pid },
      onWait: (other) => write(`waiting for the merge in ${other.folder}, process ${other.pid}\n`),
    });
    const gitHub = openGitHub({ ...options, between });
    write(`${await perform(given, { place, gitHub, options })}\n`);
    return true;
  } catch (error) {
    write(`#${number} is not merged: ${error.message}\n`);
    return false;
  } finally {
    leave?.();
  }
}
