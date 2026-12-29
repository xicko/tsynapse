import { t } from '@lingui/core/macro';
import type { AgentApproval, AgentSearchHit } from '@tsynapse/api';

import type { Host } from '@/features/terminals/hosts';

import type { ListedProject } from './arrange-projects';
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
  | { readonly kind: 'questions'; readonly key: string }
  | { readonly kind: 'found'; readonly key: string; readonly items: readonly AgentSearchHit[] }
  | {
      readonly kind: 'more';
      readonly key: 'more';
      readonly title: string;
      readonly show: () => void;
    }
  | {
      readonly kind: 'computers';
      readonly key: 'computers';
      readonly hosts: readonly Host[];
      readonly words: string;
    }
  | { readonly kind: 'tmux'; readonly key: string; readonly items: readonly TmuxAgent[] }
  | {
      readonly kind: 'tmux part';
      readonly key: 'tmux';
      readonly rows: readonly (readonly TmuxAgent[])[];
      readonly watched: readonly string[];
      readonly isAlone: boolean;
    }
  | {
      readonly kind: 'projects';
      readonly key: string;
      readonly items: readonly ListedProject[];
    };

function inRowsOf<Item>(size: number, items: readonly Item[]): readonly (readonly Item[])[] {
  const count = Math.ceil(items.length / size);
  return Array.from({ length: count }, (_, row) => items.slice(row * size, (row + 1) * size));
}

function projectRows(
  title: string,
  projects: readonly ListedProject[],
  columns: number,
): readonly OverviewRow[] {
  if (projects.length === 0) return [];
  return [
    { kind: 'heading', key: title, title },
    ...inRowsOf(columns, projects).map((items) => ({
      kind: 'projects' as const,
      key: items.map(({ project }) => project.id).join(),
      items,
    })),
  ];
}

const tmuxCards = (agents: readonly TmuxAgent[], columns: number) =>
  inRowsOf(columns, agents).map((items) => ({
    kind: 'tmux' as const,
    key: `tmux ${items.map(({ key }) => key).join()}`,
    items,
  }));

const telling = ['claude', 'codex'];
const canTell = ({ agent, session }: TmuxAgent) =>
  telling.includes(agent.name) && !session.isSilent;

function tmuxPart(
  agents: readonly TmuxAgent[],
  columns: number,
  isAlone: boolean,
): readonly OverviewRow[] {
  if (agents.length === 0) return [];
  return [
    {
      kind: 'tmux part',
      key: 'tmux',
      rows: inRowsOf(columns, agents),
      watched: [...new Set(agents.filter(canTell).map(({ session }) => session.nodeId))],
      isAlone,
    },
  ];
}

export function foundRows(
  hits: readonly AgentSearchHit[],
  tmuxAgents: readonly TmuxAgent[],
  columns: number,
): readonly OverviewRow[] {
  return [
    ...tmuxCards(tmuxAgents, columns),
    ...inRowsOf(columns, hits).map((items) => ({
      kind: 'found' as const,
      key: `found ${items.map(({ session }) => session.id).join()}`,
      items,
    })),
  ];
}

export function overviewRows(
  overview: Overview,
  tmuxAgents: readonly TmuxAgent[],
  columns: number,
): readonly OverviewRow[] {
  const { approvals, questions, pinned, still, running, news, earlier } = overview;
  const approvalRows = inRowsOf(columns, approvals).map((items) => ({
    kind: 'approvals' as const,
    key: items.map(({ id }) => id).join(),
    items,
  }));
  const rows: readonly OverviewRow[] = [
    ...(approvals.length > 0
      ? [{ kind: 'heading' as const, key: 'approvals', title: t`Needs your answer` }]
      : []),
    ...approvalRows,
    ...(questions.length > 0 ? [{ kind: 'questions' as const, key: 'questions' }] : []),
    ...projectRows(t`Pinned`, pinned, columns),
    ...projectRows(t`No progress`, still, columns),
    ...projectRows(t`Working now`, running, columns),
    ...projectRows(t`Since you looked`, news, columns),
    ...projectRows(t`Earlier`, earlier, columns),
  ];
  return [...rows, ...tmuxPart(tmuxAgents, columns, rows.length === 0)];
}
