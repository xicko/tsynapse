import { existsSync } from 'node:fs';
import { resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

import { openHistory } from './reason/history.mjs';

const shown = 5;
const usage = 'usage: pnpm reason <file>:<line>, <file>:<first>-<last> or <commit>';

function section(name, text) {
  return `${name}:${text.startsWith('- ') ? '\n' : ' '}${text}`;
}

function tell(history, commit, told) {
  const parts = [history.describe(commit)];
  const request = history.requestOf(commit);
  if (!request) {
    if (!history.isOnMain(commit)) parts.push('It is not on main yet.');
  } else if (told.has(request.title)) parts.push(`${request.title}, see above`);
  else {
    const { title, problem, why, ideas, plans } = request;
    told.add(title);
    parts.push([title, ...plans, problem].filter(Boolean).join('\n'));
    if (why) parts.push(section('Why', why));
    if (ideas) parts.push(section('Ideas weighed', ideas));
  }
  const repairs = history.repairsOf(commit);
  if (repairs.length > 0) parts.push(['Repaired later:', ...repairs].join('\n'));
  return parts.join('\n\n');
}

export function explain(place, { folder, from = folder, environment = process.env }) {
  const history = openHistory({ folder, environment });
  const [, path, first, last = first] = /^(.+):(\d+)(?:-(\d+))?$/.exec(place) ?? [];
  if (!path) {
    const commit = history.find(place);
    if (!commit) throw new Error(`"${place}" is no line and no commit\n${usage}`);
    return tell(history, commit, new Set());
  }
  const file = [resolve(from, path), resolve(folder, path)].find((name) => existsSync(name));
  if (!file) throw new Error(`there is no file ${path}`);
  const commits = history.commitsOf(file, first, last);
  if (commits.length === 0) return 'Nobody has committed this yet.';
  const told = new Set();
  const texts = commits.slice(0, shown).map((commit) => tell(history, commit, told));
  const others = commits.slice(shown).map((commit) => history.describe(commit).split('\n', 1)[0]);
  if (others.length > 0) texts.push(['Older commits:', ...others].join('\n'));
  return texts.join('\n\n---\n\n');
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [place, ...more] = process.argv.slice(2);
  try {
    if (!place || more.length > 0) throw new Error(usage);
    const folder = fileURLToPath(new URL('..', import.meta.url));
    console.log(explain(place, { folder, from: process.env.INIT_CWD }));
  } catch (error) {
    console.error(error.message);
    process.exit(1);
  }
}
