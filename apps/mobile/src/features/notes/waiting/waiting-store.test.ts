import { storage } from '@/storage/storage';

import { savedWaiting, useWaitingStore } from './waiting-store';

const hub = 'http://hub.test:7420';
const olderPlace = 'waiting-note/';
const { add, remove } = useWaitingStore.getState();
const inTheOlderPlace = () =>
  storage.getAllKeys().filter((key) => key.startsWith(olderPlace)).length;

afterEach(() => {
  for (const { id } of savedWaiting()) remove(id);
});

test('a message for one device waits where an older app does not look', () => {
  add(hub, 'For all');
  add(hub, 'For one', 'desk');
  expect(inTheOlderPlace()).toBe(1);
  expect(savedWaiting().map(({ body, recipientId }) => [body, recipientId])).toEqual([
    ['For all', undefined],
    ['For one', 'desk'],
  ]);
});

test('a saved message that lost its device is never sent to all', () => {
  add(hub, 'For one', 'desk');
  const [saved] = savedWaiting();
  const { recipientId: _, ...withoutDevice } = saved ?? { recipientId: '', id: '' };
  storage.set(`waiting-message/${withoutDevice.id}`, JSON.stringify(withoutDevice));
  expect(savedWaiting()).toEqual([]);
});
