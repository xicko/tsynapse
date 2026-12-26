import type { DevicePackages, PackageList } from '@tsynapse/api';

import { sentence, type Obstacle } from '@/features/nodes/capabilities';
import { timeAgo } from '@/time/format-time';

const managerNames: Readonly<Record<PackageList['manager'], string>> = {
  homebrew: 'Homebrew',
  app_store: 'App Store',
  winget: 'winget',
  apt: 'apt',
};

const kindNames: Readonly<Record<NonNullable<Package['kind']>, string | undefined>> = {
  formula: undefined,
  cask: 'App',
  store: 'Microsoft Store',
};

type Package = PackageList['packages'][number];

export const notOffered: Obstacle = {
  title: 'Does not offer a shell',
  help: 'The hub asks for the programs in the same way as for a shell. Turn the shell on in the desktop app there.',
};

export const noProgram: Obstacle = {
  title: 'tsyn does not run there',
  help: 'Set it up under Settings > Computers.',
};

export const managerName = (manager: PackageList['manager']) => managerNames[manager];

export const countOf = (lists: readonly PackageList[]) =>
  lists.reduce((sum, { packages }) => sum + packages.length, 0);

export const kindOf = ({ kind }: Package) => (kind ? kindNames[kind] : undefined);

export function summaryOf({ items, readAt }: DevicePackages, now: number): string | undefined {
  if (!readAt) return undefined;
  const count = countOf(items);
  return `${count === 1 ? '1 program' : `${count} programs`}, read ${timeAgo(readAt, now)}`;
}

export function titleOf({ manager, packages }: PackageList): string {
  return `${managerName(manager)} · ${packages.length}`;
}

export function troubleOf(
  { problem, readAt }: PackageList,
  { readAt: lastReadAt }: DevicePackages,
  now: number,
): string | undefined {
  if (!problem) return undefined;
  const said = sentence(problem);
  return readAt === lastReadAt ? said : `${said} This list was read ${timeAgo(readAt, now)}.`;
}

export function withWords(lists: readonly PackageList[], typed: string): readonly PackageList[] {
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
