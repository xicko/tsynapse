import type { KeyboardEvent } from 'react';

import { moveFocus } from './arrow-keys';

const heldKeys = { altKey: false, ctrlKey: false, metaKey: false, shiftKey: false };

function press(key: string, from: number, held: Partial<typeof heldKeys> = {}) {
  const items = [0, 1, 2].map(() => ({ focus: jest.fn() }));
  const preventDefault = jest.fn();
  const event = {
    ...heldKeys,
    ...held,
    key,
    target: items[from] ?? {},
    currentTarget: { querySelectorAll: () => items },
    preventDefault,
  };
  moveFocus(event as unknown as KeyboardEvent<HTMLElement>);
  const focused = items.flatMap(({ focus }, place) => (focus.mock.calls.length > 0 ? [place] : []));
  expect(preventDefault).toHaveBeenCalledTimes(focused.length);
  return focused;
}

test.each([
  ['ArrowRight', 0, 1],
  ['ArrowRight', 2, 0],
  ['ArrowLeft', 1, 0],
  ['ArrowLeft', 0, 2],
  ['Home', 2, 0],
  ['End', 0, 2],
])('%s on tab %i moves to tab %i', (key, from, to) => {
  expect(press(key, from)).toEqual([to]);
});

test.each(['Enter', ' ', 'Tab', 'ArrowUp', 'a'])('%p keeps its own meaning', (key) => {
  expect(press(key, 1)).toEqual([]);
});

test.each(['altKey', 'ctrlKey', 'metaKey', 'shiftKey'])(
  'a shortcut of the browser with %s goes through',
  (held) => {
    expect(press('ArrowLeft', 1, { [held]: true })).toEqual([]);
  },
);

test('a key pressed somewhere else in the list moves nothing', () => {
  expect(press('ArrowRight', 7)).toEqual([]);
});
