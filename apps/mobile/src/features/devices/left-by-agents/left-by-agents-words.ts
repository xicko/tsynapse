import type { AgentLeftover, AgentLeftoverList } from '@tsynapse/api';

import { revealHidden } from '@/features/agents/text/plain-text';
import { filesText } from '@/features/agents/changes/counts';
import { formatBytes } from '@/features/files/file-facts';
import { lastPart } from '@/features/terminals/known-folders';
import { timeAgo } from '@/time/format-time';

export const leftByAgents = 'Left by agents';

const mostNamed = 3;

const sizeOf = ({ sizeBytes = 0 }: AgentLeftover) => sizeBytes;

export const sizeText = ({ sizeBytes }: AgentLeftover) =>
  sizeBytes === undefined ? '' : formatBytes(sizeBytes);

const largestFirst = (items: readonly AgentLeftover[]) =>
  [...items].sort((one, other) => sizeOf(other) - sizeOf(one));

export const nameOf = ({ folder }: Pick<AgentLeftover, 'folder'>) => revealHidden(lastPart(folder));

export const isMeasuring = ({ items, weighing }: AgentLeftoverList) =>
  weighing || items.some(({ sizeBytes }) => sizeBytes === undefined);

export const inOrder = ({ items, weighing }: AgentLeftoverList): readonly AgentLeftover[] =>
  weighing ? items : largestFirst(items);

function whatIsOnlyThere({ files, commits, ignoredCount }: AgentLeftover): readonly string[] {
  return [
    ...(files > 0 ? [`${filesText(files)} not committed`] : []),
    ...(commits
      ? [`${commits.toLocaleString('en')} ${commits === 1 ? 'commit' : 'commits'} not merged`]
      : []),
    ...(ignoredCount > 0 ? [`${filesText(ignoredCount)} that Git ignores`] : []),
    ...(commits === undefined ? ['no main branch to compare with'] : []),
  ];
}

export function whyItStays(left: AgentLeftover): string {
  const { sessionId, locked, unread } = left;
  const reasons = [
    ...(sessionId ? ['a session uses it'] : []),
    ...(locked ? ['locked in Git'] : []),
    ...(unread ? ['could not be read'] : whatIsOnlyThere(left)),
  ];
  const text = reasons.length > 0 ? reasons.join(', ') : 'all of it is merged';
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export const detailOf = (left: AgentLeftover, now: number) =>
  `${whyItStays(left)} · changed ${timeAgo(left.changedAt, now)}`;

export function summaryOf({ items, weighing }: AgentLeftoverList): string {
  if (items.length === 0) return 'No worktrees';
  const count = items.length === 1 ? '1 worktree' : `${items.length} worktrees`;
  const bytes = items.reduce((sum, item) => sum + sizeOf(item), 0);
  if (weighing)
    return bytes > 0 ? `${count}, ${formatBytes(bytes)} so far` : `${count}, measuring…`;
  return `${count}, ${formatBytes(bytes)}`;
}

export function largestOf({ items, weighing }: AgentLeftoverList): string | undefined {
  if (weighing) return undefined;
  const named = largestFirst(items)
    .filter((item) => sizeOf(item) > 0)
    .slice(0, mostNamed)
    .map((item) => `${nameOf(item)} (${formatBytes(sizeOf(item))})`);
  return named.length > 0 ? named.join(', ') : undefined;
}
