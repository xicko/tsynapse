import { plural, t } from '@lingui/core/macro';
import type { AgentLeftover, AgentLeftoverList } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
import { formatBytes } from '@/features/files/file-facts';
import { lastPart } from '@/features/terminals/known-folders';
import { timeAgo } from '@/time/format-time';

export const leftByAgents = t`Left by agents`;

const mostNamed = 3;

const sizeOf = ({ sizeBytes = 0 }: AgentLeftover) => sizeBytes;

export const sizeText = ({ sizeBytes }: AgentLeftover) =>
  sizeBytes === undefined ? '' : formatBytes(sizeBytes);

const largestFirst = (items: readonly AgentLeftover[]) =>
  [...items].sort((one, other) => sizeOf(other) - sizeOf(one));

export const nameOf = ({ folder }: Pick<AgentLeftover, 'folder'>) => revealHidden(lastPart(folder));

export const isMeasuring = ({ items, weighing, caches = [] }: AgentLeftoverList) =>
  weighing || [...items, ...caches].some(({ sizeBytes }) => sizeBytes === undefined);

export const inOrder = ({ items, weighing }: AgentLeftoverList): readonly AgentLeftover[] =>
  weighing ? items : largestFirst(items);

function whatIsOnlyThere({ files, commits, ignoredCount }: AgentLeftover): readonly string[] {
  return [
    plural(files, { 0: '', one: '# file not committed', other: '# files not committed' }),
    commits === undefined
      ? t`no main branch to compare with`
      : plural(commits, { 0: '', one: '# commit not merged', other: '# commits not merged' }),
    plural(ignoredCount, {
      0: '',
      one: '# file that Git ignores',
      other: '# files that Git ignores',
    }),
  ].filter(Boolean);
}

export function whyItStays(left: AgentLeftover): string {
  const { sessionId, locked, unread } = left;
  const reasons = [
    ...(sessionId ? [t`a session uses it`] : []),
    ...(locked ? [t`locked in Git`] : []),
    ...(unread ? [t`could not be read`] : whatIsOnlyThere(left)),
  ];
  const text = reasons.length > 0 ? reasons.join(', ') : t`all of it is merged`;
  return text.charAt(0).toUpperCase() + text.slice(1);
}

export const buildBytes = ({ builds = [] }: AgentLeftover) =>
  builds.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);

export function detailOf(left: AgentLeftover, now: number): string {
  const time = timeAgo(left.changedAt, now);
  const bytes = buildBytes(left);
  const size = formatBytes(bytes);
  return [
    whyItStays(left),
    ...(bytes > 0 ? [t`${size} in build folders`] : []),
    t`changed ${time}`,
  ].join(' · ');
}

export function summaryOf({ items, weighing }: AgentLeftoverList): string {
  if (items.length === 0) return t`No worktrees`;
  const count = plural({ count: items.length }, { one: '# worktree', other: '# worktrees' });
  const bytes = items.reduce((sum, item) => sum + sizeOf(item), 0);
  const size = formatBytes(bytes);
  if (!weighing) return `${count}, ${size}`;
  return [count, bytes > 0 ? t`${size} so far` : t`measuring…`].join(', ');
}

export function largestOf({ items, weighing }: AgentLeftoverList): string | undefined {
  if (weighing) return undefined;
  const named = largestFirst(items)
    .filter((item) => sizeOf(item) > 0)
    .slice(0, mostNamed)
    .map((item) => `${nameOf(item)} (${formatBytes(sizeOf(item))})`);
  return named.length > 0 ? named.join(', ') : undefined;
}
