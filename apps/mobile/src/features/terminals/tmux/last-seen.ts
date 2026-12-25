import type { TmuxSessionList } from '@tsynapse/api';

export function withLastSeen(
  answer: TmuxSessionList,
  before: TmuxSessionList | undefined,
): TmuxSessionList {
  const silent = new Set(answer.silentNodeIds);
  const lastSeen = before?.items.filter(({ nodeId }) => silent.has(nodeId)) ?? [];
  return lastSeen.length > 0 ? { ...answer, items: [...answer.items, ...lastSeen] } : answer;
}
