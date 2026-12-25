import { act } from '@testing-library/react-native';

import {
  endLive,
  hearLive,
  isListening,
  recognizer,
  resetRecognizer,
} from '../../testing/fake-recognizer';

import { openSession } from './session';

jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('../../testing/fake-recognizer'),
);

const minute = 60_000;
const wait = (duration: number) => act(() => jest.advanceTimersByTimeAsync(duration));
const open = (onWords: (words: string) => void = () => undefined) =>
  openSession({ continuous: true }, onWords);

beforeEach(() => {
  jest.useFakeTimers();
  resetRecognizer();
});
afterEach(() => jest.useRealTimers());

test('a session starts only when the one before it has ended', async () => {
  const heardFirst: string[] = [];
  const heardSecond: string[] = [];
  const first = open((words) => heardFirst.push(words));
  const second = open((words) => heardSecond.push(words));
  await wait(minute);
  hearLive('one');
  expect(recognizer.listened).toHaveLength(1);
  endLive('network');
  await expect(first.ended).resolves.toBe('network');
  await wait(0);
  hearLive('two');
  expect([heardFirst, heardSecond]).toEqual([['one'], ['two']]);
  second.abort();
  await wait(0);
  await expect(second.ended).resolves.toBe('aborted');
  expect(recognizer.events).toEqual(['live starts', 'live ends', 'live starts', 'live ends']);
});

test('a session that is given up while it waits never starts', async () => {
  const first = open();
  const second = open();
  await wait(0);
  second.abort();
  await expect(second.ended).resolves.toBe('aborted');
  expect(isListening()).toBe(true);
  first.abort();
  await wait(0);
  await first.ended;
  expect(recognizer.listened).toHaveLength(1);
});

test('a session that is given up before it runs ends as well', async () => {
  const session = open();
  await act(() => Promise.resolve());
  session.abort();
  await wait(0);
  await expect(session.ended).resolves.toBe('aborted');
  expect(recognizer.events).toEqual([]);
});

test('a session that cannot start ends with the reason', async () => {
  recognizer.startError = 'audio-capture';
  const session = open();
  await wait(10);
  await expect(session.ended).resolves.toBe('audio-capture');
});

test('a session that never answers is over after two seconds', async () => {
  const session = open();
  await wait(0);
  recognizer.hangs = true;
  session.abort();
  await wait(2_000);
  await expect(session.ended).resolves.toBe('aborted');
});
