import type { AgentSession, Node } from '@tsynapse/api';

import { clockTime } from '@/time/format-time';

import { revealHidden } from './text/plain-text';

const shortBreak = 60_000;

export function standstillOf(
  { state, quietSince, lastTool }: AgentSession,
  computer: Pick<Node, 'connected' | 'disconnectedAt'> | undefined,
  now: number,
): string | undefined {
  if (state !== 'starting' && state !== 'working') return undefined;
  if (computer?.connected === false) {
    const since = computer.disconnectedAt;
    if (!since) return 'Computer away';
    return now - Date.parse(since) < shortBreak
      ? undefined
      : `Computer away since ${clockTime(since, now)}`;
  }
  if (!quietSince) return undefined;
  const quiet = `Quiet since ${clockTime(quietSince, now)}`;
  return lastTool ? `${quiet}, last: ${revealHidden(lastTool)}` : quiet;
}
