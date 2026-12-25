import type { AgentApproval, AgentSession } from '@tsynapse/api';

import type { TmuxAgent } from './tmux-agents';
import type { Overview } from './use-overview';

export type OverviewRow =
  | {
      readonly kind: 'heading';
      readonly key: string;
      readonly title: string;
      readonly note?: string;
    }
  | { readonly kind: 'approvals'; readonly key: string; readonly items: readonly AgentApproval[] }
  | { readonly kind: 'tmux'; readonly key: string; readonly items: readonly TmuxAgent[] }
  | {
      readonly kind: 'sessions';
      readonly key: string;
      readonly news: boolean;
      readonly items: readonly AgentSession[];
    };

function inRowsOf<Item>(size: number, items: readonly Item[]): readonly (readonly Item[])[] {
  const count = Math.ceil(items.length / size);
  return Array.from({ length: count }, (_, row) => items.slice(row * size, (row + 1) * size));
}

function sessionRows(
  title: string,
  sessions: readonly AgentSession[],
  columns: number,
  news: boolean,
): readonly OverviewRow[] {
  if (sessions.length === 0) return [];
  return [
    { kind: 'heading', key: title, title },
    ...inRowsOf(columns, sessions).map((items) => ({
      kind: 'sessions' as const,
      key: items.map(({ id }) => id).join(),
      news,
      items,
    })),
  ];
}

function tmuxRows(agents: readonly TmuxAgent[], columns: number): readonly OverviewRow[] {
  if (agents.length === 0) return [];
  return [
    {
      kind: 'heading',
      key: 'tmux',
      title: 'In tmux',
      note: 'Started on the computer. Open one to go on in its terminal.',
    },
    ...inRowsOf(columns, agents).map((items) => ({
      kind: 'tmux' as const,
      key: `tmux ${items.map(({ key }) => key).join()}`,
      items,
    })),
  ];
}

export function overviewRows(
  overview: Overview,
  tmuxAgents: readonly TmuxAgent[],
  columns: number,
): readonly OverviewRow[] {
  const { approvals, still, running, news, earlier } = overview;
  const approvalRows = inRowsOf(columns, approvals).map((items) => ({
    kind: 'approvals' as const,
    key: items.map(({ id }) => id).join(),
    items,
  }));
  return [
    ...(approvals.length > 0
      ? [{ kind: 'heading' as const, key: 'approvals', title: 'Needs your answer' }]
      : []),
    ...approvalRows,
    ...sessionRows('Stands still', still, columns, false),
    ...sessionRows('Working now', running, columns, false),
    ...sessionRows('Since you looked', news, columns, true),
    ...tmuxRows(tmuxAgents, columns),
    ...sessionRows('Earlier', earlier, columns, false),
  ];
}
