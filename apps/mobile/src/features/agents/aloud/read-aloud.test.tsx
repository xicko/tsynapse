import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';
import type { Aloud, EndOfReading } from 'tsynapse-native';

import { useLockStore } from '@/lock/lock-store';
import { phone } from '@/testing/fake-phone';

import { installVoicePage, microphoneButton, press } from '../testing/voice-page';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('expo-local-authentication', () => ({
  ...jest.requireActual<object>('expo-local-authentication'),
  authenticateAsync: () => Promise.resolve({ success: false }),
}));
const mockAwake = new Set<string>();
jest.mock('expo-keep-awake', () => ({
  ...jest.requireActual<object>('expo-keep-awake'),
  activateKeepAwakeAsync: (tag: string) => Promise.resolve(void mockAwake.add(tag)),
  deactivateKeepAwake: (tag: string) => Promise.resolve(void mockAwake.delete(tag)),
}));
jest.mock('expo-audio', () => jest.requireActual<object>('../testing/fake-microphone'));
jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('../testing/fake-recognizer'),
);
jest.mock('../voice/on-device/engine', () =>
  jest.requireActual<object>('../voice/on-device/engine.android.ts'),
);
jest.mock('./engine/engine', () => jest.requireActual<object>('./engine/engine.android.ts'));

const { agents, appState } = installVoicePage();

const start = 'Read aloud';
const stop = 'Stop reading aloud';
const text = 'The port of the settings page is taken by another program.\n\nI chose the next one.';

type Speech = { readonly language: string; readonly pieces: readonly string[] };
let speeches: Speech[] = [];
let end: (ending: EndOfReading) => void;
let opened = 0;

beforeEach(() => {
  speeches = [];
  opened = 0;
  phone.aloud = {
    read: (language, pieces) => {
      speeches.push({ language, pieces });
      return new Promise((resolve) => (end = resolve));
    },
    stop: () => end('stopped'),
    openVoiceSettings: () => {
      opened += 1;
      return true;
    },
  } satisfies Aloud;
});

const buttons = (name: string) => screen.queryAllByRole('button', { name });

async function open(...texts: readonly string[]) {
  const session = agents.session({ state: 'idle' });
  agents.write(session, ...texts.map((words) => ({ text: words })));
  await agents.open(`/agents/${session.id}`);
  await waitFor(() => expect(buttons(start)).toHaveLength(texts.length));
}

async function startReading() {
  press(start);
  await waitFor(() => expect(speeches).toHaveLength(1));
  expect(buttons(stop)).toHaveLength(1);
}

const isQuiet = () => waitFor(() => expect(buttons(stop)).toHaveLength(0));

test('reads the answer in its language, and offers it again at the end', async () => {
  await open(text);
  await startReading();
  expect(speeches).toEqual([
    {
      language: 'en',
      pieces: [
        'The port of the settings page is taken by another program.',
        'I chose the next one.',
      ],
    },
  ]);
  act(() => end('done'));
  await isQuiet();
  expect(buttons(start)).toHaveLength(1);
});

test('reads one answer at a time', async () => {
  await open(text, `${text}\n\nThis is the second answer.`);
  const [first, second] = buttons(start);
  if (first) fireEvent.press(first);
  await waitFor(() => expect(speeches).toHaveLength(1));
  if (second) fireEvent.press(second);
  await waitFor(() => expect(speeches).toHaveLength(2));
  expect(speeches[1]?.pieces).toContain('This is the second answer.');
  expect([buttons(start).length, buttons(stop).length]).toEqual([1, 1]);
});

test('the screen stays on for the second answer when the first one ends late', async () => {
  await open(text, `${text}\n\nThis is the second answer.`);
  const [first, second] = buttons(start);
  if (first) fireEvent.press(first);
  await waitFor(() => expect(speeches).toHaveLength(1));
  const endFirst = end;
  jest.spyOn(phone.aloud as Aloud, 'stop').mockImplementation(() => undefined);
  if (second) fireEvent.press(second);
  await waitFor(() => expect(speeches).toHaveLength(2));
  await act(() => {
    endFirst('stopped');
    return Promise.resolve();
  });
  expect(mockAwake.size).toBe(1);
  await act(() => {
    end('done');
    return Promise.resolve();
  });
  expect(mockAwake.size).toBe(0);
});

const ends: readonly (readonly [string, () => void, number])[] = [
  ['a press on Stop', () => press(stop), 1],
  ['leaving the page', () => act(() => router.push('/agents/new')), 1],
  ['speaking to the agent', () => press(microphoneButton), 1],
  ['a lock', () => act(() => useLockStore.setState({ lockEnabled: true, unlocked: false })), 1],
  ['another app in front', () => appState.change('background'), 1],
  ['a call', () => act(() => end('stopped')), 0],
];

test.each(ends)('%s ends it', async (_, happens, stops) => {
  await open(text);
  await startReading();
  const stopped = jest.spyOn(phone.aloud as Aloud, 'stop');
  happens();
  await isQuiet();
  expect(stopped).toHaveBeenCalledTimes(stops);
});

test('without a voice on the phone it says so, and leads to the settings for voices', async () => {
  await open('Бүх тест амжилттай боллоо.\n\nТөв тохиргооны файлыг нэг удаа уншаад хадгална.');
  await startReading();
  expect(speeches[0]?.language).toBe('mn');
  act(() => end('no_voice'));
  expect(
    await screen.findByText('No voice on this device speaks the language of this answer'),
  ).toBeOnTheScreen();
  press('Open settings');
  expect(opened).toBe(1);
  await isQuiet();
});

test('is not offered where nothing on the device can speak', async () => {
  phone.aloud = null;
  const session = agents.session({ state: 'idle' });
  agents.write(session, { text });
  await agents.open(`/agents/${session.id}`);
  await screen.findByRole('button', { name: 'Copy answer' });
  expect(buttons(start)).toHaveLength(0);
});
