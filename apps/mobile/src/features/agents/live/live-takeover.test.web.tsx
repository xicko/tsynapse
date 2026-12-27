import type { AgentEvent } from '@tsynapse/api';
import { useState, useSyncExternalStore } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { until } from '@/testing/turns';

import { TimelineList } from '../sessions/timeline-list';

import { createLiveBlocks } from './live-blocks';
import { LiveMessage } from './live-message';

const text = 'The checkout test fails because the cart is empty.';
const stored: AgentEvent = { sequence: 2, kind: 'message', text, at: '2026-01-02T03:04:05Z' };
const held = jest.fn();
const nothing = () => undefined;
const place = { current: null };

const live = createLiveBlocks();

function List() {
  const [isStored, setIsStored] = useState(false);
  const { blocks } = useSyncExternalStore(live.subscribe, live.getState);
  const row = isStored
    ? { kind: 'live', live: 'a', event: stored }
    : { kind: 'live', live: 'a', block: blocks[0] };
  return (
    <>
      <button onClick={() => setIsStored(true)} />
      <TimelineList
        ref={place}
        rows={isStored || blocks.length > 0 ? [row] : []}
        keyOf={({ live: id }) => id}
        renderRow={({ live: id, block, event }) => (
          <LiveMessage live={live} id={id} block={block} event={event} />
        )}
        header={<></>}
        footer={<></>}
        opensAt="end"
        follows
        onMoved={nothing}
        onHeld={held}
        onResized={nothing}
      />
    </>
  );
}

class Watcher implements Partial<IntersectionObserver> {
  observe() {}
  unobserve() {}
}

const shown = () =>
  [...document.querySelectorAll('span, div')].filter(
    ({ children, textContent }) => children.length === 0 && textContent.startsWith('The checkout'),
  );

beforeEach(() => Object.assign(window, { IntersectionObserver: Watcher }));

test('the stored message is drawn by the same element that showed it live', async () => {
  const remove = await drawInBrowser(<List />, 390, 844);
  await doing(() => {
    live.show({ type: 'snapshot', blocks: [], ended: [] });
    live.show({ type: 'open', block: { id: 'a', kind: 'message', text } });
  });
  await until(() => shown()[0]?.textContent === text, 'The soft edge is still there');
  const [before, ...others] = shown();
  expect(before?.textContent).toBe(text);
  expect(others).toEqual([]);
  const changes: MutationRecord[] = [];
  const observer = new MutationObserver((records) => changes.push(...records));
  observer.observe(document.body, { childList: true, characterData: true, subtree: true });
  await doing(() => document.querySelector('button')?.click());
  await doing(() => live.forget(['a']));
  observer.disconnect();
  expect(shown()).toEqual([before]);
  expect(changes).toEqual([]);
  await remove();
});

test('a wheel that turns up holds the list for a moment', async () => {
  const remove = await drawInBrowser(<List />, 390, 844);
  const list = document.querySelector('[data-testid=timeline]');
  await doing(() => list?.dispatchEvent(new WheelEvent('wheel', { deltaY: 5 })));
  expect(held).not.toHaveBeenCalled();
  await doing(() => list?.dispatchEvent(new WheelEvent('wheel', { deltaY: -5 })));
  await until(() => held.mock.calls.length > 1, 'The list is still held');
  expect(held.mock.calls).toEqual([[true], [false]]);
  await remove();
});
