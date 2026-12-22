import type { HubEvent } from '@tsynapse/api';

import type { News } from './hub-news';
import { createNewsDesk } from './news-desk';

const event = (id: string, type: 'note.created' | 'device.updated' = 'note.created') =>
  ({ id, type, at: '2026-01-02T03:04:05Z', data: { noteId: id, deviceId: 'other' } }) as HubEvent;

const toNews = (events: readonly HubEvent[]): News[] =>
  events.map(({ id }) => ({ title: id, body: 'text' }));

let watched = false;
const shown: News[] = [];
const read = jest.fn((events: readonly HubEvent[]) => Promise.resolve(toNews(events)));

function open() {
  return createNewsDesk({ read, show: (news) => shown.push(news), isWatched: () => watched });
}

beforeEach(() => {
  jest.useFakeTimers();
  watched = false;
  shown.length = 0;
  read.mockClear();
  read.mockImplementation((events) => Promise.resolve(toNews(events)));
});
afterEach(() => jest.useRealTimers());

test('a single message is shown soon, and other events are not', async () => {
  const desk = open();
  desk.receive(event('device', 'device.updated'));
  desk.receive(event('one'));
  await jest.advanceTimersByTimeAsync(600);
  expect(shown).toEqual([{ title: 'one', body: 'text' }]);
});

test('a flood becomes one message at a time', async () => {
  const desk = open();
  for (let sent = 0; sent < 100; sent += 1) {
    desk.receive(event(`note-${sent}`));
    await jest.advanceTimersByTimeAsync(100);
  }
  await jest.advanceTimersByTimeAsync(10_000);
  expect(shown.length).toBeLessThanOrEqual(4);
  expect(shown[1]).toEqual({ title: 'tsynapse', body: '50 new messages from your devices' });
  expect(read.mock.calls.flatMap(([events]) => events)).toHaveLength(100);
});

test('nothing is read or shown while the window is in front', async () => {
  const desk = open();
  watched = true;
  desk.receive(event('one'));
  await jest.advanceTimersByTimeAsync(600);
  expect(read).not.toHaveBeenCalled();
  watched = false;
  await jest.advanceTimersByTimeAsync(20_000);
  expect(shown).toEqual([]);
});

test('a hub that fails once does not stop later messages', async () => {
  const desk = open();
  read.mockRejectedValueOnce(new Error('away'));
  desk.receive(event('lost'));
  await jest.advanceTimersByTimeAsync(6_000);
  desk.receive(event('next'));
  await jest.advanceTimersByTimeAsync(600);
  expect(shown.map(({ title }) => title)).toEqual(['next']);
});

test('an answer that comes after the hub was left is not shown', async () => {
  const desk = open();
  const { promise, resolve } = Promise.withResolvers<News[]>();
  read.mockReturnValueOnce(promise);
  desk.receive(event('late'));
  await jest.advanceTimersByTimeAsync(600);
  desk.close();
  resolve(toNews([event('late')]));
  await jest.advanceTimersByTimeAsync(6_000);
  desk.receive(event('later'));
  await jest.advanceTimersByTimeAsync(6_000);
  expect(shown).toEqual([]);
});
