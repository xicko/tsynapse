import type { AgentEvent } from '@tsynapse/api';

export type FinishedAnswers = {
  readonly newest: number | undefined;
  readonly placed: readonly number[];
};

export function finishedAnswers(events: readonly AgentEvent[]): FinishedAnswers {
  const placed: number[] = [];
  let written: number | undefined;
  let newest: number | undefined;
  for (const { kind, text, tool, detail, forkable, sequence } of events) {
    if (kind === 'error' || (kind === 'state' && text !== 'idle')) continue;
    if (kind === 'state') {
      if (written !== undefined && !tool && !detail) {
        newest = written;
        if (forkable) placed.push(written);
      }
      written = undefined;
    } else {
      newest = undefined;
      written = kind === 'message' ? sequence : undefined;
    }
  }
  return { newest, placed };
}
