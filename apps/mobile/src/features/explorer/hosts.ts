import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';

import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { explorerOfPhone } from './phone-provider';
import { here } from './spot';

export const capability = 'explorer';

export type Host = { readonly deviceId: string; readonly name?: string };
export type Waiting = { readonly node: Node; readonly obstacle: Obstacle };
export type Hosts = {
  readonly open: readonly Host[];
  readonly away: readonly Host[];
  readonly waiting: readonly Waiting[];
};

export const notOffered: Obstacle = {
  title: t`Not turned on there`,
  help: t`Turn on "Show all files" in the app there, or install again and add explorer to its --capabilities.`,
};

const needsUpdate: Obstacle = {
  title: t`tsynapse there needs an update first`,
  help: t`Update it under Devices.`,
};

const isBehind = ({ update }: Node) => update !== undefined && update.state !== 'current';

const thisPhone: readonly Host[] = explorerOfPhone ? [{ deviceId: here }] : [];

const offers = (words: readonly string[]) => words.includes(capability);

export function hostsIn(nodes: readonly Node[]): Hosts {
  const hosts = nodes
    .filter(({ capabilities }) => offers(capabilities))
    .map(({ id, displayName, connected }) => ({ deviceId: id, name: displayName, connected }));
  return {
    open: [...thisPhone, ...hosts.filter(({ connected }) => connected)],
    away: hosts.filter(({ connected }) => !connected),
    waiting: nodes.flatMap((node) => {
      if (!node.connected || offers(node.capabilities)) return [];
      const obstacle = obstacleTo(node, capability, isBehind(node) ? needsUpdate : notOffered);
      return obstacle ? [{ node, obstacle }] : [];
    }),
  };
}

export const hostIn = ({ open, away }: Hosts, deviceId: string): Host | undefined =>
  [...open, ...away].find((host) => host.deviceId === deviceId);

export const areWorthATab = ({ open, away, waiting }: Hosts) =>
  open.length > 0 ||
  away.length > 0 ||
  waiting.some(({ obstacle }) => obstacle !== notOffered && obstacle !== needsUpdate);

export function useHosts() {
  const query = useNodes();
  useTellMissing(query, t`computers`);
  const { data, isPending } = query;
  const hosts = hostsIn(data ?? []);
  return { hosts, areAsked: isPending, hasSome: areWorthATab(hosts) };
}
