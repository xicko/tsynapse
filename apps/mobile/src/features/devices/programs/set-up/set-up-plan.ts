import type {
  ChosenList,
  DevicePackages,
  Node,
  PackageList,
  RememberedComputer,
} from '@tsynapse/api';

import { listsOf } from '../programs-words';

export type Program = PackageList['packages'][number];

export type Offer = {
  readonly manager: PackageList['manager'];
  readonly missing: readonly Program[];
  readonly there: number;
  readonly unnumbered: readonly string[];
};

type Target = { readonly id: string; readonly os: string };

export const keyOf = (manager: PackageList['manager'], { kind, name }: Program) =>
  `${manager}:${kind ?? ''}:${name}`;

export type Source = {
  readonly deviceId: string;
  readonly name: string;
  readonly remembered?: RememberedComputer;
};

export function sourcesFor(
  target: Target,
  remembered: readonly RememberedComputer[],
  nodes: readonly Pick<Node, 'id' | 'displayName' | 'leftTailnet'>[] = [],
): readonly Source[] {
  const alike = remembered
    .filter(
      ({ deviceId, os, programs }) => deviceId !== target.id && os === target.os && programs > 0,
    )
    .sort((one, other) => other.programs - one.programs)
    .map((one) => ({ deviceId: one.deviceId, name: one.name, remembered: one }));
  const known = new Set(alike.map(({ deviceId }) => deviceId));
  const others = nodes
    .filter(({ id, leftTailnet }) => id !== target.id && !leftTailnet && !known.has(id))
    .map(({ id, displayName }) => ({ deviceId: id, name: displayName }));
  return [...alike, ...others];
}

function keysOn({ items, readAt }: DevicePackages): ReadonlySet<string> {
  const current = items.filter((list) => list.readAt === readAt);
  return new Set(
    current.flatMap(({ manager, packages }) => packages.map((entry) => keyOf(manager, entry))),
  );
}

export function offersFor(
  source: DevicePackages,
  target: DevicePackages | undefined,
): readonly Offer[] {
  const there = target ? keysOn(target) : new Set<string>();
  return source.items.map(({ manager, packages }) => {
    const absent = packages.filter((entry) => !there.has(keyOf(manager, entry)));
    const canInstall = ({ number }: Program) => manager !== 'app_store' || number !== undefined;
    return {
      manager,
      missing: absent.filter(canInstall),
      there: packages.length - absent.length,
      unnumbered: absent.filter((entry) => !canInstall(entry)).map(({ name }) => name),
    };
  });
}

const plainName = (name: string) =>
  name
    .slice(name.lastIndexOf('/') + 1)
    .toLowerCase()
    .replace(/[\s_-]+/g, '-');

export function byHand(
  { others }: DevicePackages,
  target: DevicePackages | undefined,
): readonly Program[] {
  const current = target ? listsOf(target).filter(({ readAt }) => readAt === target.readAt) : [];
  const there = new Set(
    current.flatMap(({ packages }) => packages.map(({ name }) => plainName(name))),
  );
  return (others?.names ?? [])
    .filter((name) => !there.has(plainName(name)))
    .map((name) => ({ name }));
}

export function chosenFrom(
  offers: readonly Offer[],
  skipped: ReadonlySet<string>,
): readonly ChosenList[] {
  return offers
    .map(({ manager, missing }) => ({
      manager,
      packages: missing.filter((entry) => !skipped.has(keyOf(manager, entry))),
    }))
    .filter(({ packages }) => packages.length > 0);
}
