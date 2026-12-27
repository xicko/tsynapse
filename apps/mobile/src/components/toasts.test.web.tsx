import { showToast, timeToAct, ToastHost } from '@tsynapse/ui';
import { act } from 'react';

import { drawInBrowser } from '@/testing/draw-in-browser';

const missed = jest.fn();
let remove: () => Promise<void>;

const message = () => document.querySelector('[role=alert]');
const undo = () => document.querySelector<HTMLElement>('button');
const pass = (duration: number) =>
  act(() => {
    jest.advanceTimersByTime(duration);
  });

function point(type: 'pointerover' | 'pointermove' | 'pointerout') {
  const event = new MouseEvent(type, { bubbles: true, relatedTarget: document.body });
  act(() => void message()?.dispatchEvent(event));
}

beforeEach(async () => {
  missed.mockReset();
  remove = await drawInBrowser(<ToastHost />);
  jest.useFakeTimers();
  act(() => {
    const action = { label: 'Undo', onPress: jest.fn(), onMissed: missed };
    showToast({ title: 'Note deleted', action });
  });
});

afterEach(async () => {
  jest.useRealTimers();
  await remove();
});

test('the time to undo stands still while the pointer is on the message', () => {
  point('pointerover');
  pass(timeToAct - 1);
  point('pointermove');
  pass(10 * timeToAct);
  expect(message()).not.toBeNull();
  expect(missed).not.toHaveBeenCalled();
  point('pointerout');
  pass(timeToAct - 1);
  expect(message()).not.toBeNull();
  pass(1);
  expect(message()).toBeNull();
  expect(missed).toHaveBeenCalledTimes(1);
});

test('a pointer that rests where the message appears does not hold it', () => {
  point('pointerover');
  pass(timeToAct);
  expect(message()).toBeNull();
  expect(missed).toHaveBeenCalledTimes(1);
});

test('the time to undo stands still while the button has the focus', () => {
  act(() => undo()?.focus());
  point('pointermove');
  point('pointerout');
  pass(10 * timeToAct);
  expect(message()).not.toBeNull();
  act(() => undo()?.blur());
  pass(timeToAct);
  expect(message()).toBeNull();
  expect(missed).toHaveBeenCalledTimes(1);
});
