import { act, fireEvent, screen } from '@testing-library/react-native';
import { router } from 'expo-router';
import { StyleSheet, type TextStyle } from 'react-native';

import { useDraftStore } from '@/drafts/draft-store';

import { breakMicrophone, microphone, recordedFiles } from '../testing/fake-microphone';
import { endLive, hearLive, isListening, recognizer } from '../testing/fake-recognizer';
import { button, field, installVoicePage, minute, press, stopButton } from '../testing/voice-page';

jest.mock('expo-audio', () => jest.requireActual<object>('../testing/fake-microphone'));
jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('../testing/fake-recognizer'),
);
jest.mock('./on-device/engine', () => jest.requireActual<object>('./on-device/engine.android.ts'));

const { agents, appState, sent, openSession, speakFor, comesAfterwards, closeApp } =
  installVoicePage();

const hint = 'Your words appear here';
const later = 'Your words appear after Stop';

const colorOf = (words: string) =>
  StyleSheet.flatten<TextStyle>(screen.getByText(words).props['style'] as TextStyle)?.color;

async function goOn() {
  press('Continue recording');
  await screen.findByRole('button', { name: stopButton });
  await agents.wait(0);
}

test('the words appear while somebody speaks, and settle', async () => {
  await openSession();
  await speakFor(1_000);
  expect(screen.getByText(hint)).toBeOnTheScreen();
  hearLive('fix the');
  expect(screen.queryByText(hint)).toBeNull();
  const open = colorOf('fix the');
  hearLive('fix the test');
  expect(screen.queryByText('fix the')).toBeNull();
  hearLive('Fix the test.', { areSettled: true });
  expect(colorOf('Fix the test.')).not.toBe(open);
  hearLive('then');
  expect(screen.getByText('Fix the test. then')).toBeOnTheScreen();
  expect(colorOf(' then')).toBe(open);
  hearLive('Then push.', { areSettled: true });
  expect(screen.getByText('Fix the test. Then push.')).toBeOnTheScreen();
  expect(field()).toHaveDisplayValue('');
});

test('only the recognizer on the phone listens, in English, and it keeps no sound', async () => {
  await openSession();
  await speakFor(1_000);
  expect(recognizer.listened).toEqual([
    {
      lang: 'en-US',
      requiresOnDeviceRecognition: true,
      continuous: true,
      interimResults: true,
      addsPunctuation: true,
      maxAlternatives: 1,
    },
  ]);
});

test('a long pause ends nothing and sends nothing', async () => {
  await openSession();
  await speakFor(5_000);
  hearLive('I think', { areSettled: true });
  await agents.wait(10 * minute);
  expect(isListening()).toBe(true);
  expect(recognizer.listened).toHaveLength(1);
  expect(button(stopButton)).toBeEnabled();
  expect(sent()).toEqual([]);
  hearLive('we should wait');
  expect(screen.getByText('I think we should wait')).toBeOnTheScreen();
});

test('no word is announced, because the microphone would hear it', async () => {
  await openSession();
  await speakFor(1_000);
  hearLive('Fix the test.', { areSettled: true });
  let host: typeof screen.root | null = screen.getByText('Fix the test.');
  while (host) {
    expect(host.props['aria-live']).toBeUndefined();
    expect(host.props['accessibilityLiveRegion']).toBeUndefined();
    host = host.parent;
  }
});

test.each([
  ['fails', 'network'],
  ['ends too early', undefined],
])('live text that %s leaves the recording and its text whole', async (_, error) => {
  recognizer.answers = [{ segments: ['Fix the test.', 'Then push it.'] }];
  await openSession();
  await speakFor(5_000);
  hearLive('fix the te');
  endLive(error);
  await agents.wait(300);
  expect(screen.getByText('fix the te')).toBeOnTheScreen();
  expect(microphone.running).toBeDefined();
  expect(button(stopButton)).toBeEnabled();
  expect(isListening()).toBe(false);
  await agents.wait(300);
  hearLive('then push');
  expect(screen.getByText('fix the te then push')).toBeOnTheScreen();
  await agents.wait(5_000);
  press(stopButton);
  await comesAfterwards('Fix the test. Then push it.');
});

test('live text that never works is tried less and less often, and says so', async () => {
  recognizer.liveError = 'client';
  await openSession();
  await speakFor(2_000);
  expect(screen.getByText(hint)).toBeOnTheScreen();
  await agents.wait(10_000);
  expect(screen.getByText(later)).toBeOnTheScreen();
  const early = recognizer.listened.length;
  expect(early).toBeLessThanOrEqual(5);
  await agents.wait(10 * minute);
  expect(recognizer.listened.length - early).toBeLessThanOrEqual(22);
  expect(button(stopButton)).toBeEnabled();
  recognizer.liveError = undefined;
  await agents.wait(minute);
  hearLive('at last');
  expect(screen.getByText('at last')).toBeOnTheScreen();
  expect(screen.queryByText(later)).toBeNull();
});

test('where live text does not work, no room is kept for it the next time', async () => {
  recognizer.liveError = 'client';
  await openSession();
  await speakFor(20_000);
  press(stopButton);
  await comesAfterwards('Hello.');
  const tries = recognizer.listened.length;
  await speakFor(5_000);
  expect(screen.queryByText(hint)).toBeNull();
  expect(screen.queryByText(later)).toBeNull();
  expect(recognizer.listened).toHaveLength(tries);
  microphone.loudness = -160;
  await agents.wait(4_000);
  expect(screen.getByText(/There is no sound/)).toBeOnTheScreen();
  press('Cancel the recording');
  await agents.wait(11 * minute);
  recognizer.liveError = undefined;
  microphone.loudness = -30;
  await speakFor(1_000);
  expect(screen.getByText(hint)).toBeOnTheScreen();
});

test('the file is read only after the live session has ended', async () => {
  await openSession();
  await speakFor(5_000);
  hearLive('hello');
  press(stopButton);
  await agents.wait(400);
  expect(isListening()).toBe(true);
  hearLive('hello there');
  await agents.wait(200);
  expect(isListening()).toBe(false);
  expect(screen.getByText('hello there')).toBeOnTheScreen();
  expect(screen.getByText('Turning it into text…')).toBeOnTheScreen();
  await comesAfterwards('Hello.');
  expect(recognizer.events).toEqual(['live starts', 'live ends', 'file starts', 'file ends']);
});

test('the text comes from the file, also when the live words are complete', async () => {
  recognizer.answers = [{ segments: ['Fix the test.'] }];
  await openSession();
  await speakFor(5_000);
  hearLive('Fix the rest.', { areSettled: true });
  press(stopButton);
  await comesAfterwards('Fix the test.');
  expect(recognizer.started).toHaveLength(1);
});

test('a live session that never answers holds up the text for two seconds at most', async () => {
  await openSession();
  await speakFor(5_000);
  recognizer.hangs = true;
  press(stopButton);
  await agents.wait(2_000);
  expect(recognizer.started).toEqual([]);
  await agents.wait(600);
  expect(recognizer.started).toHaveLength(1);
  await comesAfterwards('Hello.');
});

test('a late event of the live session does not get into the text of the file', async () => {
  recognizer.late = ['Old words'];
  recognizer.answers = [{ segments: ['New words.'] }];
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  await comesAfterwards('New words.');
});

test('cancel ends the recording and the live session', async () => {
  await openSession();
  await speakFor(5_000);
  hearLive('fix the test');
  press('Cancel the recording');
  await agents.wait(0);
  expect(microphone.running).toBeUndefined();
  expect(isListening()).toBe(false);
  await agents.wait(minute);
  expect(recognizer.listened).toHaveLength(1);
  expect(recognizer.started).toEqual([]);
  expect(field()).toHaveDisplayValue('');
});

test.each<[string, () => unknown]>([
  ['the app goes to the background', () => appState.change('background')],
  ['the page is left', () => act(() => router.push('/settings'))],
  ['the phone ends the recording', breakMicrophone],
])('the live session ends when %s', async (_, happens) => {
  await openSession();
  await speakFor(5_000);
  await happens();
  await agents.wait(0);
  expect(isListening()).toBe(false);
  await agents.wait(minute);
  expect(recognizer.listened).toHaveLength(1);
});

test('go on shows the words from before the pause and adds to them', async () => {
  recognizer.answers = [{ segments: ['Before.'] }, { segments: ['After.'] }];
  await openSession();
  await speakFor(5_000);
  hearLive('before');
  appState.change('background');
  await agents.wait(0);
  appState.change('active');
  await agents.wait(0);
  await goOn();
  expect(screen.getByText('before')).toBeOnTheScreen();
  hearLive('after');
  expect(screen.getByText('before after')).toBeOnTheScreen();
  press(stopButton);
  await comesAfterwards('Before. After.');
});

test('after a restart it shows that there are earlier words', async () => {
  const session = await openSession();
  await speakFor(5_000);
  hearLive('before');
  await closeApp();
  await agents.open(`/agents/${session.id}`);
  await screen.findByText(/The app was closed/);
  await goOn();
  expect(screen.getByText(hint)).toBeOnTheScreen();
  hearLive('after');
  expect(screen.getByText('… after')).toBeOnTheScreen();
});

test('a file that is still being read is not disturbed by a new recording', async () => {
  recognizer.answers = [{ segments: ['First message.'] }];
  const first = await openSession();
  const second = agents.session({ state: 'idle' });
  await speakFor(minute);
  press(stopButton);
  await agents.wait(1_000);
  act(() => router.replace(`/agents/${second.id}`));
  await agents.wait(1_000);
  const [microphoneHere] = screen.getAllByRole('button', { name: 'Speak a message' }).slice(-1);
  if (microphoneHere) fireEvent.press(microphoneHere);
  await agents.wait(1_000);
  expect(microphone.running).toBeDefined();
  expect(isListening()).toBe(false);
  await agents.wait(10_000);
  expect(Object.entries(useDraftStore.getState().texts)).toEqual([
    [expect.stringContaining(first.id), 'First message.'],
  ]);
  expect(isListening()).toBe(true);
  expect(recognizer.events).not.toContain('file is destroyed');
  hearLive('second');
  expect(screen.getByText('second')).toBeOnTheScreen();
});

test('when nothing is heard, that is said in the room of the words', async () => {
  await openSession();
  await speakFor(5_000);
  hearLive('fix the test');
  microphone.loudness = -160;
  await agents.wait(4_000);
  expect(screen.getByText(/There is no sound/)).toBeOnTheScreen();
  expect(screen.queryByText('fix the test')).toBeNull();
  microphone.loudness = -30;
  await agents.wait(1_000);
  expect(screen.getByText('fix the test')).toBeOnTheScreen();
  expect(recordedFiles()).toHaveLength(1);
});
