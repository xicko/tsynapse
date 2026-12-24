import { createLiveBlocks, isLeaving, leavingTime } from './live-blocks';
import type { LiveBlock, LiveFrame } from './live-frames';

const message = (id: string, text: string): LiveBlock => ({ id, kind: 'message', text });
const thinking = (id: string, text: string): LiveBlock => ({ id, kind: 'thinking', text });
const snapshot = (...blocks: readonly LiveBlock[]): LiveFrame => ({
  type: 'snapshot',
  blocks,
  ended: [],
});
const done = (id: string, sequence?: number): LiveFrame => ({
  type: 'done',
  ending: { id, sequence },
});

function liveBlocks(...frames: readonly LiveFrame[]) {
  const live = createLiveBlocks();
  for (const frame of frames) live.show(frame);
  const ids = () => live.getState().blocks.map(({ id }) => id);
  return { live, ids };
}

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('pieces join to one text, and only a change of the blocks changes the state', () => {
  const { live, ids } = liveBlocks(snapshot(), { type: 'open', block: message('a', 'Hel') });
  const before = live.getState();
  const told = jest.fn();
  live.subscribe(told);
  live.show({ type: 'text', id: 'a', text: 'lo' });
  expect(live.textOf('a')).toBe('Hello');
  expect(live.getState()).toBe(before);
  expect(told).toHaveBeenCalledTimes(1);
  live.show({ type: 'text', id: 'unknown', text: 'x' });
  expect(ids()).toEqual(['a']);
});

test('a finished message stays until its stored event is on the page', () => {
  const { live, ids } = liveBlocks(snapshot(message('a', 'Hello')), done('a', 12));
  jest.advanceTimersByTime(60_000);
  expect(ids()).toEqual(['a']);
  live.forget(['a']);
  expect(ids()).toEqual([]);
  expect(live.textOf('a')).toBe('');
});

test('a message that was thrown away leaves, and is gone afterwards', () => {
  const { live, ids } = liveBlocks(snapshot(message('a', 'Hello')), done('a'));
  expect(live.getState().blocks.map(isLeaving)).toEqual([true]);
  expect(live.textOf('a')).toBe('Hello');
  jest.advanceTimersByTime(leavingTime);
  expect(ids()).toEqual([]);
});

test('thoughts and output end at once, and their text stays while they fold away', () => {
  const { live, ids } = liveBlocks(snapshot(thinking('t', 'Hm')), done('t'));
  expect(ids()).toEqual([]);
  expect(live.textOf('t')).toBe('Hm');
  live.show({ type: 'open', block: thinking('u', 'So') });
  expect(live.textOf('t')).toBe('');
});

test('after a lost connection the text goes on without a gap and without a repeat', () => {
  const { live, ids } = liveBlocks(snapshot(message('a', 'one ')), {
    type: 'text',
    id: 'a',
    text: 'two ',
  });
  live.lose();
  expect(live.getState().isConnected).toBe(false);
  expect(live.textOf('a')).toBe('one two ');
  live.show(snapshot(message('a', 'one two three ')));
  live.show({ type: 'text', id: 'a', text: 'four' });
  expect(live.textOf('a')).toBe('one two three four');
  expect(ids()).toEqual(['a']);
});

test('what ended during a lost connection is known from the next snapshot', () => {
  const { live } = liveBlocks(snapshot(message('a', 'one'), message('b', 'two')));
  live.lose();
  live.show({
    type: 'snapshot',
    blocks: [message('c', 'three')],
    ended: [{ id: 'a', sequence: 20 }],
  });
  const [a, b, c] = live.getState().blocks;
  expect(a?.end).toEqual({ sequence: 20 });
  expect(b && isLeaving(b)).toBe(true);
  expect(c).toMatchObject({ id: 'c', end: undefined, floor: 20 });
});

test('only what began while the page was watching comes in with a motion, and once', () => {
  const { live } = liveBlocks(snapshot(message('a', 'one')), {
    type: 'open',
    block: message('b', 'two'),
  });
  expect([live.isNew('a'), live.isNew('b')]).toEqual([false, true]);
  live.enter('b');
  expect(live.isNew('b')).toBe(false);
});

test('a message whose event passed by without being shown leaves', () => {
  const { live } = liveBlocks(snapshot(message('a', 'one')), done('a', 12));
  live.sawEvents(11);
  expect(live.getState().blocks.map(isLeaving)).toEqual([false]);
  live.sawEvents(12);
  expect(live.getState().blocks.map(isLeaving)).toEqual([true]);
});

test('nothing is left when the turn is over', () => {
  const { live, ids } = liveBlocks(snapshot(message('a', 'one'), thinking('t', 'Hm')));
  live.rest();
  expect(ids()).toEqual(['a']);
  jest.advanceTimersByTime(leavingTime);
  expect(ids()).toEqual([]);
});

test('a very long output keeps its end', () => {
  const { live } = liveBlocks(snapshot({ id: 'o', kind: 'output', text: 'x'.repeat(9_000) }));
  live.show({ type: 'text', id: 'o', text: 'end' });
  expect(live.textOf('o')).toHaveLength(8_000);
  expect(live.textOf('o').endsWith('xend')).toBe(true);
});
