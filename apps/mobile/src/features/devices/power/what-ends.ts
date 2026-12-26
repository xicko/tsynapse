import type { Api, Device } from '@tsynapse/api';

import { isRunning, type Transfer } from '@/features/files/transfers/transfer';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';

import type { PowerAction } from './power-words';

const patience = 4_000;
const mostSessions = 100;
const runningStates = ['starting', 'working', 'waiting'] as const;

export type Ends = {
  readonly agents: number;
  readonly terminals: number;
  readonly transfers: number;
};

function counted(count: number, one: string, many: string): readonly string[] {
  return count === 0 ? [] : [`${count} ${count === 1 ? one : many}`];
}

function listed(parts: readonly string[]): string {
  if (parts.length < 2) return parts.join('');
  return `${parts.slice(0, -1).join(', ')} and ${parts.at(-1)}`;
}

export function sentenceAbout(action: PowerAction, ends: Ends | undefined): string {
  if (!ends) return 'What runs there could not be checked.';
  const parts = [
    ...counted(ends.agents, 'running agent', 'running agents'),
    ...counted(ends.terminals, 'open terminal', 'open terminals'),
    ...counted(ends.transfers, 'transfer', 'transfers'),
  ];
  if (parts.length === 0) return 'No agent, terminal or transfer runs there.';
  const loss = action === 'sleep' ? 'This stands still until it wakes' : 'This ends there';
  return `${loss}: ${listed(parts)}.`;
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
