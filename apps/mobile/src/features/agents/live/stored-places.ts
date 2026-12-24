import type { AgentEvent } from '@tsynapse/api';

import type { LiveState, ShownBlock } from './live-blocks';

export type StoredPlaces = ReadonlyMap<number, string>;

export const nothingPlaced: StoredPlaces = new Map();

const tellingLength = 24;

type Written = { readonly state: LiveState; readonly places: StoredPlaces };

type Search = {
  readonly live: LiveState;
  readonly textOf: (id: string) => string;
  readonly events: readonly AgentEvent[];
};

export function waitingMessages({ state, places }: Written): readonly ShownBlock[] {
  const placed = new Set(places.values());
  return state.blocks.filter(({ id, kind }) => kind === 'message' && !placed.has(id));
}

function messagesAfter(events: readonly AgentEvent[], floor: number): readonly AgentEvent[] {
  const found: AgentEvent[] = [];
  for (let index = events.length - 1; index >= 0; index -= 1) {
    const event = events[index];
    if (!event || event.sequence <= floor) break;
    if (event.kind === 'message') found.unshift(event);
  }
  return found;
}

function isSameText(stored: string, written: string, mayBeShort: boolean): boolean {
  if (written === '' || stored === '') return false;
  if (stored === written) return true;
  if (written.length < tellingLength && !mayBeShort) return false;
  return stored.startsWith(written) || written.startsWith(stored);
}

export function placeStored(places: StoredPlaces, { live, textOf, events }: Search): StoredPlaces {
  const waiting = waitingMessages({ state: live, places });
  if (waiting.length === 0) return places;
  const placed = new Set<string>();
  const next = new Map(places);
  const floor = Math.min(...waiting.map((block) => block.floor));
  const messages = messagesAfter(events, floor);

  const place = (isStoredAs: (event: AgentEvent, block: ShownBlock) => boolean) => {
    for (const block of waiting) {
      if (placed.has(block.id)) continue;
      const event = messages.find((one) => !next.has(one.sequence) && isStoredAs(one, block));
      if (!event) continue;
      next.set(event.sequence, block.id);
      placed.add(block.id);
    }
  };
  place(({ sequence }, { end }) => sequence === end?.sequence);
  place(
    ({ sequence, text = '' }, { id, floor: after, end }) =>
      end?.sequence === undefined &&
      sequence > after &&
      isSameText(text, textOf(id), !live.isConnected),
  );
  return next.size === places.size ? places : next;
}
