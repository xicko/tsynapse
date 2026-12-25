import { spawnSync } from 'node:child_process';

export const marks = ['v*', 'released/*'];
const main = 'origin/main';
const shownLength = 12;

function git(folder, ...options) {
  const { status, stdout } = spawnSync('git', options, { cwd: folder, encoding: 'utf8' });
  return status === 0 ? stdout.trim() : undefined;
}

export function lastRelease(folder) {
  const listed = git(
    folder,
    ...['tag', '--list', '--merged', 'HEAD', '--no-contains', 'HEAD', '--sort=-creatordate'],
    ...marks,
  );
  if (listed === undefined) throw new Error('Git cannot list the releases');
  const [name] = listed.split('\n');
  if (name) return { name, isMarked: true };
  const shared = git(folder, 'merge-base', main, 'HEAD');
  return shared ? { name: shared.slice(0, shownLength), isMarked: false } : undefined;
}

export function hasFile(folder, reference, path) {
  return git(folder, 'cat-file', '-e', `${reference}:${path}`) !== undefined;
}

export function markRelease(folder, version) {
  const name = `released/${version}`;
  return git(folder, 'tag', '--force', name, 'HEAD') === undefined ? undefined : name;
}
