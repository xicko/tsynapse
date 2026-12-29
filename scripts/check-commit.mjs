import { execFileSync, spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';

import { lookAtRange, lookAtText } from './private/look.mjs';

const types = 'feat|fix|refactor|perf|docs|test|chore|build|ci|style|revert';
const format = new RegExp(`^(${types})\\([a-z0-9._/-]+\\)(!?): (\\S.*)$`);
const ofGit =
  /^(Merge (branch|branches|remote-tracking|tag|commit|pull request) |(fixup|squash|amend)! )/;
const revertOfGit = /^Revert "/;
const lineOfRevert = /^This reverts commit [0-9a-f]+\b.*$/gm;
const attribution = /^(co-authored-by:|.*generated with \[?claude)/im;
const masked = /^(noreply@github\.com|[^@\s]+@users\.noreply\.git(hub|lab)\.com)$/;
const shownDifference = /^# -+ >8 -+$/m;
const needsReason = ['fix', 'perf', 'refactor', 'revert'];
const maxLength = 100;

const reasonsSaidLater = {
  '0d866ff2480bd6a0f1dfc329cff4afe6a11e20a7':
    'Text has no property "ms", so the value was not pushed to the end and the types failed. ' +
    '"ml" is the margin that Text and its types know.',
};

const howToRepair =
  'To change the last commit: git commit --amend --reset-author, then git push --force-with-lease. ' +
  'For an earlier one: git rebase -i origin/main, with "reword" before it.';

const keys = {
  Refs: { form: /^#\d+(, #\d+)*$/, example: '#12' },
  Fixes: { form: /^[0-9a-f]{12,40}$/, example: '4be1f0a92c3d', meaning: 'brought the fault' },
  Upstream: { form: /^https:\/\/\S+$/, example: 'https://…', meaning: 'shows a cause outside' },
};
const known = Object.entries(keys)
  .map(([key, { example, meaning }]) => `"${key}: ${example}"${meaning ? ` (${meaning})` : ''}`)
  .join(', ');
const looksLikeKey = /^(refs|fixes|upstream|closes)(:? +#\d+|: +\S+)/gim;

function readKeys(body) {
  const output = execFileSync('git', ['interpret-trailers', '--parse', '--no-divider'], {
    input: `subject\n\n${body}\n`,
    encoding: 'utf8',
  });
  return output.split('\n').filter((line) => line && !line.startsWith('Signed-off-by:'));
}

function isBelow(commit) {
  const given = ['merge-base', '--is-ancestor', `${commit}^{commit}`, 'HEAD'];
  return spawnSync('git', given, { stdio: 'ignore' }).status === 0;
}

function problemOfKey(line) {
  const [key] = line.split(':', 1);
  const value = line.slice(key.length + 1).trim();
  if (!Object.hasOwn(keys, key)) {
    return (
      `"${key}:" is no key here. What was checked goes into the pull request, and a last ` +
      `paragraph that is a sentence does not begin with a word and a colon. The keys are ${known}`
    );
  }
  const { form, example } = keys[key];
  if (!form.test(value)) return `write it like "${key}: ${example}", not "${line}"`;
  if (key === 'Fixes' && !isBelow(value)) return `"${line}" names no commit below this one`;
}

function problemsOfBody(body, type, isBreaking) {
  const read = readKeys(body);
  const problems = read.map(problemOfKey).filter(Boolean);
  for (const [text] of body.matchAll(looksLikeKey)) {
    if (read.some((line) => line.startsWith(text))) continue;
    problems.push(
      `"${text}" is not read as a key. Keys stand alone in the last paragraph, with a colon: ` +
        `${known}. "Closes: #12" belongs into the pull request`,
    );
  }
  const says = body
    .replace(lineOfRevert, '')
    .split('\n')
    .some((line) => /\w/.test(line) && !/^Signed-off-by:/.test(line) && !read.includes(line));
  if (!says && (isBreaking || needsReason.includes(type))) {
    problems.push(
      `a ${type}${isBreaking ? '!' : ''} says why. Write one to three sentences below the title: ` +
        'what was wrong, and why it is done this way. The code has no comments, so nobody finds ' +
        'it elsewhere',
    );
  }
  return problems;
}

function problemsOfAddresses(addresses) {
  if (addresses.every((address) => masked.test(address))) return [];
  return [
    'the address of the author or committer is not a masked one, and what is pushed stays public. ' +
      'Take the one that the settings of GitHub show under "Emails": ' +
      'git config user.email "<number>+<login>@users.noreply.github.com"',
  ];
}

function addressesOfThisCommit() {
  return ['GIT_AUTHOR_IDENT', 'GIT_COMMITTER_IDENT'].map((name) => {
    const { stdout } = spawnSync('git', ['var', name], { encoding: 'utf8' });
    return /<([^>]*)>/.exec(stdout)?.[1] ?? '';
  });
}

function partOfPerson(message) {
  const [text] = message.split(shownDifference);
  return text.split('\n').filter((line) => !line.startsWith('#'));
}

function findProblems(message, { readsBody }) {
  const lines = partOfPerson(message);
  const start = lines.findIndex((line) => line.trim() !== '');
  const subject = lines[start] ?? '';
  if (ofGit.test(subject)) return [];

  const problems = [];
  const isRevert = revertOfGit.test(subject);
  const [, type, mark, text = subject] = format.exec(subject) ?? [];
  if (!isRevert && !type) {
    problems.push(
      `expected "type(scope): concise message", such as "docs(readme): correct a typo", got ` +
        `"${subject}". The types are ${types.replaceAll('|', ', ')}`,
    );
  }
  if (!isRevert && [...text].length > maxLength) {
    problems.push(`subject text is over ${maxLength} characters`);
  }
  if (attribution.test(lines.join('\n'))) return [...problems, 'remove the attribution line'];
  if (!readsBody) return problems;
  const body = lines.slice(start + 1).join('\n');
  return [...problems, ...problemsOfBody(body, isRevert ? 'revert' : type, mark === '!')];
}

function hadThisRule(commit) {
  const given = ['grep', '--quiet', 'interpret-trailers', commit, '--', 'scripts/check-commit.mjs'];
  return spawnSync('git', given, { stdio: 'ignore' }).status === 0;
}

function problemsInRange(range) {
  const given = ['log', '--no-merges', '--format=%h%n%H%n%ae%n%ce%n%B%x00', range];
  const log = execFileSync('git', given, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
  return log
    .split('\0')
    .map((entry) => entry.trim())
    .filter(Boolean)
    .flatMap((entry) => {
      const [commit, whole, author, committer, ...lines] = entry.split('\n');
      const readsBody = hadThisRule(commit);
      const message = [...lines, '', reasonsSaidLater[whole] ?? ''].join('\n');
      const problems = findProblems(message, { readsBody });
      if (readsBody) problems.push(...problemsOfAddresses([author, committer]));
      return problems.map((problem) => `${commit}: ${problem}`);
    });
}

function problemsIn(kind, value) {
  if (kind === '--title') return findProblems(value, { readsBody: false });
  if (kind === '--range') return problemsInRange(value);
  return [
    ...findProblems(readFileSync(value, 'utf8'), { readsBody: true }),
    ...problemsOfAddresses(addressesOfThisCommit()),
  ];
}

function lookForPrivateWords(kind, value) {
  const folder = process.cwd();
  if (kind === '--range') return lookAtRange(folder, value);
  const text = kind === '--title' ? value : partOfPerson(readFileSync(value, 'utf8')).join('\n');
  return lookAtText(folder, kind === '--title' ? 'the title' : 'the message', text);
}

const [kind, value] = process.argv.slice(2);
const { note, problems: privateWords } = lookForPrivateWords(kind, value);
const problems = [...problemsIn(kind, value), ...privateWords];
if (kind === '--range' && note) console.error(note);
for (const problem of problems) console.error(problem);
if (kind === '--range' && problems.length > 0) console.error(howToRepair);
process.exit(problems.length === 0 ? 0 : 1);
