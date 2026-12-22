import { execFile } from 'node:child_process';

const patience = 60_000;
const largest = 64 * 1024 * 1024;
const outputs = [
  /(^|\/)(\.expo|\.turbo|coverage|node_modules)\//,
  /^(\.claude|\.husky\/_|\.idea|\.verify|\.worktrees|server\/bin)\//,
  /^apps\/desktop\/src-tauri\/(binaries|gen|permissions|target)\//,
  /^apps\/mobile\/((android|dist|ios)\/|expo-env\.d\.ts$|google-services\.json$)/,
  /^apps\/mobile\/modules\/[^/]+\/android\/build\//,
  /(^|\/)(\.DS_Store|\.env(\.[^/]+)?|[^/]+\.(local\.md|log|tsbuildinfo))$/,
];

export function openRepository(folder, environment) {
  const git = (...rest) =>
    new Promise((resolve, reject) => {
      const options = { cwd: folder, env: environment, maxBuffer: largest, timeout: patience };
      execFile('git', rest, options, (error, output, problem) =>
        error ? reject(new Error(problem.trim() || error.message)) : resolve(output),
      );
    });
  const holds = (...rest) =>
    git(...rest).then(
      () => true,
      () => false,
    );

  return {
    commit: async () => (await git('rev-parse', 'HEAD')).trim(),

    tree: async () => (await git('rev-parse', 'HEAD^{tree}')).trim(),

    uncommitted: async () =>
      (await git('status', '--porcelain', '--untracked-files=all')).split('\n').filter(Boolean),

    ignoredSources: async () =>
      (await git('ls-files', '--others', '--ignored', '--exclude-standard', '--directory', '-z'))
        .split('\0')
        .filter((path) => path && !outputs.some((output) => output.test(path))),

    changedSince: async (base) =>
      (await git('diff', '--name-only', '--no-renames', '-z', base, 'HEAD'))
        .split('\0')
        .filter(Boolean),

    findStale: async (base) => {
      const [, remote, branch] = /^([^/]+)\/(.+)$/.exec(base) ?? [];
      if (!remote) return `${base} is not a branch of a remote, such as origin/main`;
      const reference = `refs/remotes/${base}`;
      if (!(await holds('rev-parse', '--verify', '--quiet', reference))) {
        return `${base} is not known here. Run git fetch ${remote}`;
      }
      const known = (await git('rev-parse', reference)).trim();
      const current = await git('ls-remote', '--exit-code', remote, `refs/heads/${branch}`);
      if (!current.startsWith(known)) return `${base} has moved. Run git fetch ${remote}`;
      if (await holds('merge-base', '--is-ancestor', reference, 'HEAD')) return undefined;
      return `${base} has commits that are not in HEAD, so a merge makes another tree. Merge ${base} first`;
    },
  };
}
