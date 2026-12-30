import type { AgentProject } from '@tsynapse/api';

import { foldersFor } from './folder-plan';
import { folderThere, projectsFor } from './project-plan';
import { settingsFor } from './setting-plan';

const updatedAt = '2026-12-30T08:00:00Z';
const projectOn = (id: string, places: Readonly<Record<string, readonly string[]>>) =>
  ({
    id,
    name: id,
    repository: `example.com/acme/${id}`,
    computers: Object.entries(places).map(([nodeId, folders]) => ({ nodeId, folders, updatedAt })),
  }) as unknown as AgentProject;

const offered = (projects: readonly AgentProject[], more = {}) =>
  projectsFor({
    projects,
    clones: [],
    source: 'old',
    target: 'new',
    sourceRoots: ['/home/ann/code'],
    targetRoots: ['/Users/ann/code'],
    foldersThere: [],
    ...more,
  }).map(({ project, directory }) => `${project.id} ${directory}`);

test.each([
  [
    '/home/ann/code/work/shop',
    ['/home/ann/code'],
    ['/Users/ann/code'],
    '/Users/ann/code/work/shop',
  ],
  ['/home/ann/code/shop', ['/home/ann/code'], ['C:\\Code'], 'C:\\Code\\shop'],
  ['C:\\Code\\work\\shop', ['C:\\Code'], ['/srv/'], '/srv/work/shop'],
  ['/home/ann/shop', ['/home/ann/shop'], ['/srv'], '/srv/shop'],
  ['/home/ann/codes/shop', ['/home/ann/code'], ['/srv'], '/srv/shop'],
  ['/home/ann/code/shop', [], ['/srv'], '/srv/shop'],
])('%s keeps its place below the folder for agents', (folder, from, to, wanted) => {
  expect(folderThere(folder, from, to)).toBe(wanted);
});

test('a computer without a folder for agents gets no project', () => {
  expect(
    offered([projectOn('shop', { old: ['/home/ann/code/shop'] })], { targetRoots: [] }),
  ).toEqual([]);
});

test('only a project that is missing there and has an address is offered', () => {
  const shop = projectOn('shop', {
    old: ['/home/ann/code/shop/.worktrees/one', '/home/ann/code/shop'],
  });
  const both = projectOn('both', { old: ['/home/ann/code/both'], new: ['/Users/ann/code/both'] });
  const elsewhere = projectOn('elsewhere', { third: ['/srv/elsewhere'] });
  const { repository, ...withoutAddress } = projectOn('local', { old: ['/home/ann/code/local'] });
  expect(repository).toBeDefined();
  const all = [shop, both, elsewhere, withoutAddress];
  expect(offered(all)).toEqual(['shop /Users/ann/code/shop']);
  expect(offered(all, { foldersThere: ['/Users/ann/code/shop'] })).toEqual([]);
});

test('a limit and a policy are offered when they differ, and never a pause', () => {
  const limit = (nodeId: string, percent?: number) =>
    percent === undefined
      ? { nodeId, changedAt: updatedAt }
      : { nodeId, percent, changedAt: updatedAt };
  const differ = settingsFor('old', 'new', [limit('old', 50), limit('new')], { old: 'edit' });
  expect(differ).toEqual({ limit: 50, policy: 'edit' });
  const same = settingsFor('old', 'new', [limit('old', 50), limit('new', 50)], {
    old: 'edit',
    new: 'edit',
  });
  expect(same).toEqual({ limit: undefined, policy: undefined });
  expect(settingsFor('old', 'new', [limit('old', 0)]).limit).toBeUndefined();
});

test('a synced folder keeps a path in the home folder, and no other one', () => {
  const folder = (name: string, path: string, others: readonly string[] = []) => ({
    id: name,
    name,
    createdAt: updatedAt,
    computers: [
      { nodeId: 'old', path, kept: true },
      ...others.map((nodeId) => ({ nodeId, path, kept: true })),
    ],
  });
  const offers = foldersFor(
    [folder('Notes', '~/Notes'), folder('Papers', '/data/papers'), folder('Both', '~/B', ['new'])],
    'old',
    'new',
  );
  expect(offers.map(({ path, shown }) => [path, shown])).toEqual([
    ['~/Notes', '~/Notes'],
    [undefined, '~/Synced/Papers'],
  ]);
});
