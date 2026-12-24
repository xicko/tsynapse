import type { AgentEvent } from '@tsynapse/api';

import type { LiveState, ShownBlock } from './live-blocks';
import { nothingPlaced, placeStored } from './stored-places';

const long = 'I look at the test of the checkout first.';

function stored(sequence: number, text: string, kind: AgentEvent['kind'] = 'message'): AgentEvent {
  return { sequence, kind, text, at: '2026-01-02T03:04:05Z' };
}

function block(id: string, floor: number, sequence?: number): ShownBlock {
  const end = sequence === undefined ? undefined : { sequence };
  return { id, kind: 'message', floor, end };
}

function place(
  events: readonly AgentEvent[],
  texts: Readonly<Record<string, string>>,
  live: LiveState,
  places = nothingPlaced,
) {
  return placeStored(places, { live, events, textOf: (id) => texts[id] ?? '' });
}

const connected = (...blocks: readonly ShownBlock[]): LiveState => ({ blocks, isConnected: true });
const lost = (...blocks: readonly ShownBlock[]): LiveState => ({ blocks, isConnected: false });

test('the event that done names takes the place, whatever it says', () => {
  const live = connected(block('a', 3, 5));
  expect(place([stored(4, long), stored(5, 'Cut')], { a: long }, live)).toEqual(
    new Map([[5, 'a']]),
  );
});

test('an event that comes before done takes the place by its text', () => {
  const written = long.slice(0, 30);
  const live = connected(block('a', 3));
  expect(place([stored(4, long)], { a: written }, live)).toEqual(new Map([[4, 'a']]));
  expect(place([stored(4, long, 'prompt')], { a: written }, live)).toBe(nothingPlaced);
});

test('an older message never takes the place of a new one', () => {
  expect(place([stored(3, long)], { a: long }, connected(block('a', 3)))).toBe(nothingPlaced);
});

test('a few letters are enough only when the rest cannot come any more', () => {
  const live = block('a', 3);
  expect(place([stored(4, long)], { a: 'I l' }, connected(live))).toBe(nothingPlaced);
  expect(place([stored(4, long)], { a: 'I l' }, lost(live))).toEqual(new Map([[4, 'a']]));
  expect(place([stored(4, 'Yes')], { a: 'Yes' }, connected(live))).toEqual(new Map([[4, 'a']]));
});

test('two blocks with the same text take two events in their order', () => {
  const live = lost(block('a', 3), block('b', 3));
  const events = [stored(4, 'Done.'), stored(5, 'Done.')];
  expect(place(events, { a: 'Done.', b: 'Done.' }, live)).toEqual(
    new Map([
      [4, 'a'],
      [5, 'b'],
    ]),
  );
});

test('a place that was found stays, and nothing new is the same map', () => {
  const live = connected(block('a', 3, 4));
  const places = place([stored(4, long)], { a: long }, live);
  expect(place([stored(4, long), stored(5, long)], { a: long }, live, places)).toBe(places);
  expect(place([], {}, connected(), places)).toBe(places);
});
