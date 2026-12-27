import { plural, t } from '@lingui/core/macro';
import type { DevicePackages, Node, PackageList } from '@tsynapse/api';

import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';
import { sentence } from '@/sentences/sentence';
import { timeAgo } from '@/time/format-time';

export type ShownList = Omit<PackageList, 'manager'> & {
  readonly manager: PackageList['manager'] | 'none';
};

const managerNames: Readonly<Record<ShownList['manager'], string>> = {
  homebrew: 'Homebrew',
  app_store: 'App Store',
  winget: 'winget',
  apt: 'apt',
  none: t`Without a package manager`,
};

const kindNames: Readonly<Record<NonNullable<Package['kind']>, string | undefined>> = {
  formula: undefined,
  cask: t`App`,
  store: 'Microsoft Store',
};

type Package = PackageList['packages'][number];

const notOffered: Obstacle = {
  title: t`Does not offer a shell`,
  help: t`Turn on "Shell" in the app there.`,
};

const noProgram: Obstacle = {
  title: t`tsynapse does not run there`,
  help: t`Add it with the plus under Devices.`,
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

export const programsText = (count: number) =>
  plural(count, { one: '# program', other: '# programs' });

export function readText(count: number, readAt: string, now: number): string {
  const time = timeAgo(readAt, now);
  return [programsText(count), t`read ${time}`].join(', ');
}

export const countOf = (lists: readonly ShownList[]) =>
  lists.reduce((sum, { packages }) => sum + packages.length, 0);

export const kindOf = ({ kind }: Package) => (kind ? kindNames[kind] : undefined);

export function summaryOf(programs: DevicePackages, now: number): string | undefined {
  const { readAt } = programs;
  return readAt && readText(countOf(listsOf(programs)), readAt, now);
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
  const time = timeAgo(readAt, now);
  return readAt === lastReadAt ? said : [said, t`This list was read ${time}.`].join(' ');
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
