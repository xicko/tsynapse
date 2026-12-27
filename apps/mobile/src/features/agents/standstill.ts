import { t } from '@lingui/core/macro';
import type { AgentSession, Node } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
import { clockTime } from '@/time/format-time';

const shortBreak = 60_000;

export function standstillOf(
  { state, quietSince, lastTool }: AgentSession,
  computer: Pick<Node, 'connected' | 'disconnectedAt'> | undefined,
  now: number,
  isPaused = false,
): string | undefined {
  if (state !== 'starting' && state !== 'working') return undefined;
  if (computer?.connected === false) {
    const since = computer.disconnectedAt;
    if (!since) return t`Computer offline`;
    return now - Date.parse(since) < shortBreak
      ? undefined
      : t`Computer offline since ${{ clockTime: clockTime(since, now) }}`;
  }
  if (isPaused) return t`Paused, the limit is 0%`;
  if (!quietSince) return undefined;
  const quiet = t`Quiet since ${{ clockTime: clockTime(quietSince, now) }}`;
  return lastTool ? t`${quiet}, last: ${{ revealHidden: revealHidden(lastTool) }}` : quiet;
}
