import { plural, t } from '@lingui/core/macro';
import type { Api, Device } from '@tsynapse/api';

import { isRunning, type Transfer } from '@/features/files/transfers/transfer';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';
import { inAList } from '@/sentences/in-a-list';

import type { PowerAction } from './power-words';

const patience = 4_000;
const mostSessions = 100;
const runningStates = ['starting', 'working', 'waiting'] as const;

export type Ends = {
  readonly agents: number;
  readonly terminals: number;
  readonly transfers: number;
};

export function sentenceAbout(action: PowerAction, ends: Ends | undefined): string {
  if (!ends) return t`What runs there could not be checked.`;
  const { agents, terminals, transfers } = ends;
  const parts = [
    plural(agents, { 0: '', one: '# running agent', other: '# running agents' }),
    plural(terminals, { 0: '', one: '# open terminal', other: '# open terminals' }),
    plural(transfers, { 0: '', one: '# transfer', other: '# transfers' }),
  ].filter(Boolean);
  if (parts.length === 0) return t`No agent, terminal or transfer runs there.`;
  const all = inAList(parts);
  return action === 'sleep'
    ? t`This stands still until it wakes: ${all}.`
    : t`This ends there: ${all}.`;
}

async function agentsOn(api: Api, deviceId: Device['id']): Promise<number> {
  const pages = await Promise.all(
    runningStates.map((state) =>
      unwrap(
        api.GET('/agent-sessions', {
          params: { query: { state, limit: mostSessions } },
          fetch: hubFetchWithin(patience),
        }),
      ),
    ),
  );
  return pages.flatMap(({ items }) => items).filter(({ nodeId }) => nodeId === deviceId).length;
}

async function terminalsOn(api: Api, deviceId: Device['id']): Promise<number> {
  const { items } = await unwrap(api.GET('/terminals', { fetch: hubFetchWithin(patience) }));
  return items.filter(({ nodeId }) => nodeId === deviceId).length;
}

function transfersTo(transfers: readonly Transfer[], deviceId: Device['id']): number {
  return transfers.filter(
    (transfer) =>
      isRunning(transfer) &&
      transfer.record.kind === 'upload' &&
      transfer.record.recipientId === deviceId,
  ).length;
}

export async function whatEnds(
  api: Api,
  transfers: readonly Transfer[],
  deviceId: Device['id'],
): Promise<Ends | undefined> {
  try {
    const [agents, terminals] = await Promise.all([
      agentsOn(api, deviceId),
      terminalsOn(api, deviceId),
    ]);
    return { agents, terminals, transfers: transfersTo(transfers, deviceId) };
  } catch {
    return undefined;
  }
}
