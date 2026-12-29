import { execFileSync, spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { join } from 'node:path';

import { readRequest } from './request-text.mjs';

const main = 'origin/main';
const notCommitted = /^0+$/;
const onlyFormat = '.git-blame-ignore-revs';
const ofRequest = /^\w+ Merge pull request #\d+ |\(#\d+\)$/;
const largest = 64 * 1024 * 1024;

export function openHistory({ folder, environment }) {
  const options = { cwd: folder, env: environment, encoding: 'utf8', maxBuffer: largest };
  const tryGit = (...given) => {
    const { status, stdout, stderr } = spawnSync('git', given, options);
    return { works: status === 0, output: stdout.trim(), problem: stderr.trim() };
  };
  const git = (...given) => {
    const { works, output, problem } = tryGit(...given);
    if (!works) throw new Error(problem.replace(/^fatal: /, ''));
    return output;
  };
  const list = (...given) =>
    git(...given)
      .split('\n')
      .filter(Boolean);

  const holds = (commit, later) => tryGit('merge-base', '--is-ancestor', commit, later).works;

  const isMerge = (commit) => tryGit('rev-parse', '--verify', '--quiet', `${commit}^2`).works;

  function mergeOf(commit) {
    if (!holds(commit, main)) return undefined;
    const line = list('rev-list', '--first-parent', main);
    if (line.includes(commit)) return isMerge(commit) ? commit : undefined;
    const given = ['--merges', '--ancestry-path', '--topo-order', '--reverse', '--format=%H %s'];
    const merges = list('log', ...given, `${commit}..${main}`);
    const brought = (entry) => !holds(commit, `${entry.split(' ', 1)[0]}^1`);
    const nearest =
      merges.find((entry) => ofRequest.test(entry) && brought(entry)) ?? merges.find(brought);
    return nearest?.split(' ', 1)[0];
  }

  function askGitHub(number) {
    try {
      const given = ['pr', 'view', number, '--json', 'body', '--jq', '.body'];
      return { text: execFileSync('gh', given, { ...options, stdio: ['ignore', 'pipe', 'pipe'] }) };
    } catch (error) {
      const reason = error.stderr?.trim().split('\n').at(-1) || error.message;
      return { problem: `its text stands only at GitHub, and gh cannot read it: ${reason}` };
    }
  }

  return {
    commitsOf(path, first, last) {
      const ignored = existsSync(join(folder, onlyFormat))
        ? ['--ignore-revs-file', onlyFormat]
        : [];
      const given = ['-w', '-C', ...ignored, '-L', `${first},${last}`, '--porcelain'];
      const lines = list('blame', ...given, '--', path);
      const commits = lines.map((line) => /^([0-9a-f]{40}) \d+ \d+/.exec(line)?.[1]);
      const known = new Set(commits.filter((commit) => commit && !notCommitted.test(commit)));
      if (known.size < 2) return [...known];
      return list('rev-list', '--date-order', 'HEAD').filter((commit) => known.has(commit));
    },

    find(name) {
      const { works, output } = tryGit('rev-parse', '--verify', '--quiet', `${name}^{commit}`);
      return works ? output : undefined;
    },

    describe(commit) {
      return git('show', '--no-patch', '--format=%h %as %s%n%b', commit);
    },

    isOnMain: (commit) => holds(commit, main),

    requestOf(commit) {
      const merge = mergeOf(commit);
      if (!merge) return undefined;
      const [subject, ...rest] = git('show', '--no-patch', '--format=%s%n%b', merge).split('\n');
      const old = /^Merge pull request #(\d+) /.exec(subject);
      const number = (old ?? /\(#(\d+)\)$/.exec(subject))?.[1];
      if (!number) return { title: subject, ...readRequest(rest.join('\n')) };
      const title = `#${number} ${old ? rest.join(' ').trim() : subject.replace(/ \(#\d+\)$/, '')}`;
      if (!old) return { title, ...readRequest(rest.join('\n')) };
      const { text = '', problem } = askGitHub(number);
      return { title, problem, ...readRequest(text) };
    },

    repairsOf(commit) {
      const wanted = `^Fixes: ${commit.slice(0, 12)}`;
      const given = ['--date-order', '--format=%h %as %s', `--grep=${wanted}`];
      return list('log', ...given, 'HEAD', main);
    },
  };
}
