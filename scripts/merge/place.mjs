import { execFile } from 'node:child_process';
import { existsSync } from 'node:fs';
import { dirname, join } from 'node:path';

import { removeBranch } from './branch.mjs';

const patience = 10 * 60_000;
const largest = 64 * 1024 * 1024;
const base = 'refs/remotes/origin/main';
const withoutHooks = ['-c', 'core.hooksPath=/dev/null'];
const person = { NAME: 'pnpm merge', EMAIL: 'merge@example.com' };
const signed = Object.fromEntries(
  ['AUTHOR', 'COMMITTER'].flatMap((role) =>
    Object.entries(person).map(([name, value]) => [`GIT_${role}_${name}`, value]),
  ),
);

export async function openPlace({ folder, environment }) {
  const git = (...given) =>
    new Promise((resolve, reject) => {
      const env = { ...environment, ...signed };
      const options = { cwd: folder, env, maxBuffer: largest, timeout: patience };
      execFile('git', [...withoutHooks, ...given], options, (error, output, problem) => {
        if (!error) return resolve(output.trim());
        const reason = problem.trim() || error.message;
        reject(Object.assign(new Error(reason), { code: error.code, output }));
      });
    });
  const shared = await git('rev-parse', '--path-format=absolute', '--git-common-dir');
  const place = join(dirname(shared), '.worktrees', 'merge');

  const mergeTrees = async (main, head) => {
    try {
      return await git('merge-tree', '--write-tree', '--name-only', '--no-messages', main, head);
    } catch (error) {
      if (error.code !== 1) throw error;
      const [, ...files] = error.output.trim().split('\n');
      const reason = `it conflicts with main in ${files.join(', ')}. Merge origin/main into its branch, settle that there and push`;
      throw new Error(reason);
    }
  };

  return {
    folder: place,

    async prepare(number) {
      const branches = [`+refs/heads/main:${base}`, `+refs/pull/${number}/head:refs/merge/head`];
      await git('fetch', '--quiet', '--no-tags', 'origin', ...branches);
      const main = await git('rev-parse', base);
      const head = await git('rev-parse', 'refs/merge/head');
      const tree = await mergeTrees(main, head);
      const message = `Merge pull request #${number}`;
      const commit = await git('commit-tree', tree, '-p', main, '-p', head, '-m', message);
      if (existsSync(place)) {
        await git('-C', place, 'checkout', '--quiet', '--force', '--detach', commit);
        await git('-C', place, 'clean', '--quiet', '--force', '-d');
      } else {
        await git('worktree', 'prune');
        await git('worktree', 'add', '--quiet', '--detach', place, commit);
      }
      const changed = await git('diff', '--name-only', '--no-renames', '-z', main, commit);
      return { main, head, tree, changed: changed.split('\0').filter(Boolean) };
    },

    async isNewest(main) {
      const [now] = (await git('ls-remote', 'origin', 'refs/heads/main')).split('\t');
      return now === main;
    },

    async treeOf(commit) {
      await git('fetch', '--quiet', '--no-tags', 'origin', `+refs/heads/main:${base}`);
      return git('rev-parse', `${commit}^{tree}`);
    },

    removeBranch: (branch, commit) => removeBranch({ git, branch, commit }),
  };
}
