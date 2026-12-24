import type { AgentEvent } from '@tsynapse/api';

import type { LiveState, ShownBlock } from './live-blocks';
import type { StoredPlaces } from './stored-places';

export type LiveRow = {
  readonly live: string;
  readonly block?: ShownBlock;
  readonly event?: AgentEvent;
};

type Written = { readonly state: LiveState; readonly places: StoredPlaces };

export function withLiveRows<Mark extends string>(
  rows: readonly (AgentEvent | Mark)[],
  { state, places }: Written,
): readonly (AgentEvent | Mark | LiveRow)[] {
  const placed = new Set(places.values());
  const waiting = state.blocks.filter(({ id, kind }) => kind === 'message' && !placed.has(id));
  if (waiting.length === 0 && places.size === 0) return rows;
  const stored = rows.map((row) => {
    const live = typeof row === 'string' ? undefined : places.get(row.sequence);
    return live === undefined || typeof row === 'string' ? row : { live, event: row };
  });
  return [...stored, ...waiting.map((block) => ({ live: block.id, block }))];
}
