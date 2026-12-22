import type { HubEvent } from '@tsynapse/api';

import { newsTopics, type News, type NewsReport, type NewsTopic } from './hub-news';
import { createNewsDesk } from './news-desk';

let watched = false;
let stored: News[] = [];
const shown: News[] = [];

function readStored(): Promise<NewsReport> {
  const news = stored;
  stored = [];
  return Promise.resolve({ news, failed: [] });
}

const read = jest.fn<Promise<NewsReport>, [readonly NewsTopic[]]>(readStored);

function open() {
  return createNewsDesk({ read, show: (news) => shown.push(news), isWatched: () => watched });
}

const eventOf = (type: HubEvent['type']) =>
  ({ id: 'event', type, at: '2026-01-02T03:04:05Z', data: {} }) as HubEvent;

function store(title: string) {
  stored.push({ title, body: 'text' });
  return eventOf('note.created');
}

const titles = () => shown.map(({ title }) => title);

beforeEach(() => {
  jest.useFakeTimers();
  watched = false;
  stored = [];
  shown.length = 0;
  read.mockReset();
  read.mockImplementation(readStored);
});
afterEach(() => jest.useRealTimers());

test('a single message is shown soon, and other events ask for nothing', async () => {
  const desk = open();
  desk.receive(eventOf('device.updated'));
  await jest.advanceTimersByTimeAsync(600);
  expect(read).not.toHaveBeenCalled();
  desk.receive(store('one'));
  await jest.advanceTimersByTimeAsync(600);
  expect(read.mock.calls).toEqual([[['notes']]]);
  expect(shown).toEqual([{ title: 'one', body: 'text' }]);
});

test('a flood becomes one message and one question at a time', async () => {
  const desk = open();
  for (let sent = 0; sent < 100; sent += 1) {
    desk.receive(store(`note-${sent}`));
    await jest.advanceTimersByTimeAsync(100);
  }
  await jest.advanceTimersByTimeAsync(10_000);
  expect(read.mock.calls.length).toBeLessThanOrEqual(4);
  expect(shown).toHaveLength(read.mock.calls.length);
  expect(shown[1]).toEqual({ title: 'tsynapse', body: '50 new messages from your devices' });
  expect(stored).toEqual([]);
});

test('a slow hub is not asked again before it answered', async () => {
  const desk = open();
  const { promise, resolve } = Promise.withResolvers<NewsReport>();
  read.mockReturnValueOnce(promise);
  desk.receive(store('one'));
  await jest.advanceTimersByTimeAsync(600);
  desk.receive(store('two'));
  await jest.advanceTimersByTimeAsync(60_000);
  expect(read).toHaveBeenCalledTimes(1);
  resolve({ news: [], failed: [] });
  await jest.advanceTimersByTimeAsync(6_000);
  expect(read).toHaveBeenCalledTimes(2);
});

test('what arrives while the window is in front is never shown', async () => {
  const desk = open();
  watched = true;
  desk.receive(store('one'));
  await jest.advanceTimersByTimeAsync(600);
  watched = false;
  await jest.advanceTimersByTimeAsync(20_000);
  desk.receive(store('two'));
  await jest.advanceTimersByTimeAsync(600);
  expect(titles()).toEqual(['two']);
});

test('what a hub could not say is asked again with the next event, and only then', async () => {
  const desk = open();
  read.mockResolvedValueOnce({ news: [{ title: 'job', body: 'done' }], failed: ['notes'] });
  desk.receive(store('late'));
  await jest.advanceTimersByTimeAsync(60_000);
  expect(titles()).toEqual(['job']);
  expect(read).toHaveBeenCalledTimes(1);
  desk.receive(eventOf('device.updated'));
  await jest.advanceTimersByTimeAsync(600);
  expect(read).toHaveBeenLastCalledWith(['notes']);
  expect(titles()).toEqual(['job', 'late']);
});

test('after a gap everything is asked at once', async () => {
  const desk = open();
  store('missed');
  desk.catchUp();
  await jest.advanceTimersByTimeAsync(1);
  expect(read.mock.calls).toEqual([[[...newsTopics]]]);
  expect(titles()).toEqual(['missed']);
});

test('an answer that comes after the hub was left is not shown', async () => {
  const desk = open();
  const { promise, resolve } = Promise.withResolvers<NewsReport>();
  read.mockReturnValueOnce(promise);
  desk.receive(store('late'));
  await jest.advanceTimersByTimeAsync(600);
  desk.close();
  resolve({ news: stored, failed: [] });
  await jest.advanceTimersByTimeAsync(6_000);
  desk.receive(store('later'));
  await jest.advanceTimersByTimeAsync(6_000);
  expect(shown).toEqual([]);
  expect(read).toHaveBeenCalledTimes(1);
});
