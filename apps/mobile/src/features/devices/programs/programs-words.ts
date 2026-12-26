import type { DevicePackages, Node, PackageList } from '@tsynapse/api';

import { obstacleTo, sentence, type Obstacle } from '@/features/nodes/capabilities';
import { timeAgo } from '@/time/format-time';

export type ShownList = Omit<PackageList, 'manager'> & {
  readonly manager: PackageList['manager'] | 'none';
};

const managerNames: Readonly<Record<ShownList['manager'], string>> = {
  homebrew: 'Homebrew',
  app_store: 'App Store',
  winget: 'winget',
  apt: 'apt',
  none: 'Without a package manager',
};

const kindNames: Readonly<Record<NonNullable<Package['kind']>, string | undefined>> = {
  formula: undefined,
  cask: 'App',
  store: 'Microsoft Store',
};

type Package = PackageList['packages'][number];

const notOffered: Obstacle = {
  title: 'Does not offer a shell',
  help: 'Turn on "Shell on this computer" in the app there.',
};

const noProgram: Obstacle = {
  title: 'tsynapse does not run there',
  help: 'Set it up under Settings > Computers.',
};

export function obstacleAt(deviceId: string, nodes: readonly Node[]): Obstacle | undefined {
  const node = nodes.find(({ id }) => id === deviceId);
  return node ? obstacleTo(node, 'terminal', notOffered) : noProgram;
}

export const managerName = (manager: ShownList['manager']) => managerNames[manager];

export function listsOf({ items, others }: DevicePackages): readonly ShownList[] {
  if (!others) return items;
  const { names, ...told } = others;
  return [...items, { ...told, manager: 'none', packages: names.map((name) => ({ name })) }];
}

export const countOf = (lists: readonly ShownList[]) =>
  lists.reduce((sum, { packages }) => sum + packages.length, 0);

export const kindOf = ({ kind }: Package) => (kind ? kindNames[kind] : undefined);

export function summaryOf(programs: DevicePackages, now: number): string | undefined {
  const { readAt } = programs;
  if (!readAt) return undefined;
  const count = countOf(listsOf(programs));
  return `${count === 1 ? '1 program' : `${count} programs`}, read ${timeAgo(readAt, now)}`;
}

export function titleOf({ manager, packages }: ShownList): string {
  return `${managerName(manager)} · ${packages.length}`;
}

export function troubleOf(
  { problem, readAt }: ShownList,
  { readAt: lastReadAt }: DevicePackages,
  now: number,
): string | undefined {
  if (!problem) return undefined;
  const said = sentence(problem);
  return readAt === lastReadAt ? said : `${said} This list was read ${timeAgo(readAt, now)}.`;
}

export function withWords(lists: readonly ShownList[], typed: string): readonly ShownList[] {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return lists;
  return lists
    .map((list) => ({
      ...list,
      packages: list.packages.filter(({ name }) =>
        words.every((word) => name.toLowerCase().includes(word)),
      ),
    }))
    .filter(({ packages }) => packages.length > 0);
}
