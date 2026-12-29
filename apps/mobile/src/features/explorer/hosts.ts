import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { explorerOfPhone } from './phone-provider';
import { here } from './spot';

const capability = 'explorer';

export type Host = { readonly deviceId: string; readonly name?: string };
export type Hosts = { readonly open: readonly Host[]; readonly away: readonly Host[] };

const thisPhone: readonly Host[] = explorerOfPhone ? [{ deviceId: here }] : [];

const offers = (words: readonly string[]) => words.includes(capability);

export function hostsIn(nodes: readonly Node[]): Hosts {
  const hosts = nodes
    .filter(({ capabilities }) => offers(capabilities))
    .map(({ id, displayName, connected }) => ({ deviceId: id, name: displayName, connected }));
  return {
    open: [...thisPhone, ...hosts.filter(({ connected }) => connected)],
    away: hosts.filter(({ connected }) => !connected),
  };
}

export function useHosts() {
  const query = useNodes();
  useTellMissing(query, t`computers`);
  const { data, isPending } = query;
  const hosts = hostsIn(data ?? []);
  return { hosts, areAsked: isPending, hasSome: hosts.open.length + hosts.away.length > 0 };
}
