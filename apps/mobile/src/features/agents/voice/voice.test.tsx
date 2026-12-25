import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';
import { router } from 'expo-router';
import { AppState, Linking, Platform } from 'react-native';

import { useDraftStore } from '@/drafts/draft-store';
import { storage } from '@/storage/storage';
import { installFakeAppState } from '@/testing/fake-app-state';

import { installFakeAgents } from '../testing/fake-agents';
import {
  breakMicrophone,
  bytesPerMillisecond,
  microphone,
  recordedFiles,
  recordedSound,
  resetMicrophone,
} from '../testing/fake-microphone';
import { recognizer, resetRecognizer } from '../testing/fake-recognizer';

import { savedRecordings, useRecordingStore } from './recording-store';

jest.mock('expo-audio', () => jest.requireActual<object>('../testing/fake-microphone'));
jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('../testing/fake-recognizer'),
);
jest.mock('./on-device/engine', () => jest.requireActual<object>('./on-device/engine.android.ts'));

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const agents = installFakeAgents();
const { hub } = agents;
const appState = installFakeAppState();

const runOnAndroid = (level: number) =>
  jest.spyOn(Platform, 'Version', 'get').mockReturnValue(level);

beforeEach(() => {
  resetMicrophone();
  resetRecognizer();
  runOnAndroid(33);
  AppState.currentState = 'active';
});

const minute = 60_000;
const bytesOfSilentFrame = 13;
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.press(button(name));
const field = () => screen.getByLabelText('Message to the agent');
const microphoneButton = 'Speak a message';
const stopButton = 'Stop the recording';
const sent = () => hub.requests.filter(({ method }) => method === 'POST');
const voiceKeys = () => storage.getAllKeys().filter((key) => key.startsWith('voice/'));

async function openSession() {
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  return session;
}

async function startSpeaking() {
  press(microphoneButton);
  await screen.findByRole('button', { name: stopButton });
}

async function speakFor(duration: number) {
  await startSpeaking();
  await agents.wait(duration);
}

async function comesAfterwards(text: string) {
  await waitFor(() => expect(field()).toHaveDisplayValue(text));
  expect(recordedFiles()).toEqual([]);
  expect(voiceKeys()).toEqual([]);
  expect(sent()).toEqual([]);
}

async function closeApp() {
  const kept = voiceKeys().map((key) => [key, storage.getString(key) ?? ''] as const);
  microphone.running?.save();
  screen.unmount();
  await agents.wait(0);
  for (const [key, value] of kept) storage.set(key, value);
  useRecordingStore.setState({ byDraft: savedRecordings(), doing: {}, notes: {} });
}

test('what was said becomes a draft, stays unsent and leaves no sound behind', async () => {
  recognizer.answers = [{ segments: ['Fix the test.', 'Then push.'] }];
  await openSession();
  expect(microphone.asked).toBe(0);
  await speakFor(8_000);
  expect(microphone.asked).toBe(1);
  expect(screen.getByText('0:08')).toBeOnTheScreen();
  expect(screen.queryByText(/Nothing is heard/)).toBeNull();
  expect(recordedFiles()).toHaveLength(1);
  press(stopButton);
  await comesAfterwards('Fix the test. Then push.');
});

test('the last word is still heard after Stop, which shows at once', async () => {
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  expect(screen.getByText('Turning it into text…')).toBeOnTheScreen();
  await agents.wait(400);
  expect(microphone.running).toBeDefined();
  expect(recognizer.started).toEqual([]);
  await agents.wait(200);
  expect(microphone.running).toBeUndefined();
  expect(recognizer.started).toHaveLength(1);
  expect(recordedSound()[0]?.length).toBeGreaterThanOrEqual(5_500 * bytesPerMillisecond);
  await comesAfterwards('Hello.');
});

test.each<[string, () => unknown]>([
  ['the app goes to the background', () => appState.change('background')],
  ['the page is left', () => act(() => router.push('/settings'))],
  ['the phone ends the recording', breakMicrophone],
])('after Stop it still becomes text when %s', async (_, happens) => {
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  await agents.wait(100);
  await happens();
  await agents.wait(0);
  expect(microphone.running).toBeUndefined();
  await agents.wait(2_000);
  expect(recognizer.started).toHaveLength(1);
  expect(recordedFiles()).toEqual([]);
  expect(Object.values(useDraftStore.getState().texts)).toEqual(['Hello.']);
});

test('cancel right after Stop turns nothing into text', async () => {
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  await agents.wait(100);
  press('Cancel the recording');
  await agents.wait(1_000);
  expect(microphone.running).toBeUndefined();
  expect(recognizer.started).toEqual([]);
  press('Take back');
  await agents.wait(minute);
  press('Turn into text');
  await comesAfterwards('Hello.');
});

test('a recording that is interrupted ends in silence, so its last word is found', async () => {
  await openSession();
  await speakFor(5_000);
  appState.change('background');
  await agents.wait(0);
  const [sound = new Uint8Array()] = recordedSound();
  const spoken = 5_000 * bytesPerMillisecond;
  const frames = Array.from({ length: 10 }, (_, index) => {
    const start = spoken + index * bytesOfSilentFrame;
    return [...sound.slice(start, start + bytesOfSilentFrame)];
  });
  expect(sound).toHaveLength(spoken + frames.length * bytesOfSilentFrame);
  for (const frame of frames) expect(frame.slice(0, 2)).toEqual([0xff, 0xf1]);
});

test('only the recognizer on the phone hears it, in English', async () => {
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  await comesAfterwards('Hello.');
  expect(recognizer.started).toEqual([
    expect.objectContaining({ lang: 'en-US', requiresOnDeviceRecognition: true }),
  ]);
  expect(microphone.options).toMatchObject({
    directory: 'document',
    outputFormat: 'aac_adts',
  });
});

test('no pause ends the recording or sends anything', async () => {
  recognizer.answers = [{ segments: ['I think', 'we should wait.'] }];
  await openSession();
  await speakFor(5_000);
  microphone.loudness = -58;
  await agents.wait(10 * minute);
  expect(button(stopButton)).toBeEnabled();
  expect(screen.getByText('10:05')).toBeOnTheScreen();
  expect(recognizer.started).toEqual([]);
  expect(sent()).toEqual([]);
  expect(field()).toHaveDisplayValue('');
  microphone.loudness = -20;
  await agents.wait(5_000);
  press(stopButton);
  await agents.wait(1.5 * minute);
  await comesAfterwards('I think we should wait.');
});

test('the text goes to the cursor, next to what is there', async () => {
  await openSession();
  fireEvent.changeText(field(), 'Look at this, please');
  fireEvent(field(), 'selectionChange', { nativeEvent: { selection: { start: 12, end: 12 } } });
  recognizer.answers = [{ segments: ['the new login page'] }];
  await speakFor(5_000);
  press(stopButton);
  await comesAfterwards('Look at this the new login page, please');
});

test('without a cursor the text goes to the end', async () => {
  const session = agents.session({ state: 'idle' });
  useDraftStore.setState({ texts: { [`${hub.url}/agent/${session.id}`]: 'Two things.' } });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  await speakFor(5_000);
  press(stopButton);
  await comesAfterwards('Two things. Hello.');
});

test.each([
  ['network', /could not turn it into text/],
  ['busy', /is busy/],
  ['no-speech', /No words were found/],
])('after the error %s the recording stays for another try', async (error, reason) => {
  recognizer.answers = [{ error }, { segments: ['Second time.'] }];
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  expect(await screen.findByText(reason)).toBeOnTheScreen();
  expect(recordedFiles()).toHaveLength(1);
  expect(field()).toHaveDisplayValue('');
  press('Try again');
  await comesAfterwards('Second time.');
});

test('a recognizer that stops at a pause does not lose the rest', async () => {
  recognizer.answers = [{ segments: ['Only the start'], after: 500 }, { segments: ['All of it.'] }];
  await openSession();
  await speakFor(minute);
  press(stopButton);
  expect(await screen.findByText(/stopped listening before the end/)).toBeOnTheScreen();
  expect(field()).toHaveDisplayValue('');
  press('Try again');
  await comesAfterwards('All of it.');
});

test('a recognizer that never answers is given up, and the recording stays', async () => {
  recognizer.answers = [{ neverEnds: true }];
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  await agents.wait(minute);
  expect(screen.getByText(/could not turn it into text/)).toBeOnTheScreen();
  expect(recordedFiles()).toHaveLength(1);
});

test('silence at the end of the recording does not throw the words away', async () => {
  recognizer.answers = [{ segments: ['That is all.'], error: 'no-speech' }];
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  await comesAfterwards('That is all.');
});

test('a recording survives that the app is closed in the middle', async () => {
  const session = await openSession();
  await speakFor(20_000);
  await closeApp();
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/The app was closed/)).toBeOnTheScreen();
  expect(recognizer.started).toEqual([]);
  press('Turn into text');
  await comesAfterwards('Hello.');
});

test('a failed recording can be tried again after the app was closed', async () => {
  recognizer.answers = [{ error: 'network' }];
  const session = await openSession();
  await speakFor(5_000);
  press(stopButton);
  await screen.findByText(/could not turn it into text/);
  await closeApp();
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: 'Try again' }));
  await comesAfterwards('Hello.');
});

test('in the background it pauses, and goes on only after a press', async () => {
  recognizer.answers = [{ segments: ['Before.'] }, { segments: ['After.'] }];
  await openSession();
  await speakFor(5_000);
  appState.change('background');
  await agents.wait(0);
  expect(microphone.running).toBeUndefined();
  appState.change('active');
  await agents.wait(minute);
  expect(microphone.running).toBeUndefined();
  expect(screen.getByText(/Paused/)).toBeOnTheScreen();
  expect(recognizer.started).toEqual([]);
  press('Go on recording');
  await screen.findByRole('button', { name: stopButton });
  await agents.wait(5_000);
  expect(screen.getByText('0:10')).toBeOnTheScreen();
  press(stopButton);
  await comesAfterwards('Before. After.');
});

test('a recorder that starts after the app went to the background is stopped again', async () => {
  await openSession();
  microphone.beforeStart = () => {
    AppState.currentState = 'background';
  };
  press(microphoneButton);
  await agents.wait(1_000);
  expect(microphone.running).toBeUndefined();
  expect(recordedFiles()).toEqual([]);
  expect(voiceKeys()).toEqual([]);
});

test('leaving the page pauses, and the recording waits there', async () => {
  const session = await openSession();
  await speakFor(5_000);
  act(() => router.push('/settings'));
  await agents.wait(500);
  expect(microphone.running).toBeUndefined();
  act(() => router.back());
  expect(await screen.findByText(/Paused/)).toBeOnTheScreen();
  expect(savedRecordings()).toMatchObject({
    [`${hub.url}/agent/${session.id}`]: { reason: 'away', parts: 1 },
  });
});

test('a recording that the phone ends is kept', async () => {
  await openSession();
  await speakFor(5_000);
  await breakMicrophone();
  expect(await screen.findByText(/The phone ended the recording/)).toBeOnTheScreen();
  press('Turn into text');
  await comesAfterwards('Hello.');
});

test('it says when another app has the microphone, and goes on', async () => {
  await openSession();
  await speakFor(5_000);
  microphone.loudness = -160;
  await agents.wait(4_000);
  expect(screen.getByText(/Nothing is heard/)).toBeOnTheScreen();
  microphone.loudness = -30;
  await agents.wait(1_000);
  expect(screen.queryByText(/Nothing is heard/)).toBeNull();
  expect(button(stopButton)).toBeEnabled();
});

test('cancel asks nothing and can be taken back', async () => {
  await openSession();
  await speakFor(5_000);
  press('Cancel the recording');
  await agents.wait(500);
  expect(screen.queryByRole('button', { name: stopButton })).toBeNull();
  press('Take back');
  await agents.wait(minute);
  expect(screen.getByText('What you said is still here.')).toBeOnTheScreen();
  press('Turn into text');
  await comesAfterwards('Hello.');
});

test('a cancelled recording is deleted after some seconds', async () => {
  await openSession();
  await speakFor(5_000);
  press('Cancel the recording');
  await agents.wait(1_000);
  expect(recordedFiles()).toHaveLength(1);
  await agents.wait(5_000);
  expect(recordedFiles()).toEqual([]);
  expect(voiceKeys()).toEqual([]);
});

test('a cancelled recording is deleted at the next start of the app', async () => {
  await openSession();
  await speakFor(5_000);
  press('Cancel the recording');
  await agents.wait(0);
  await closeApp();
  await agents.open('/');
  expect(recordedFiles()).toEqual([]);
  expect(voiceKeys()).toEqual([]);
});

test('a recording goes with its session', async () => {
  jest.mocked(confirm).mockResolvedValue(true);
  hub.answer('delete', '/agent-sessions/{sessionId}', undefined);
  const session = agents.session({ state: 'idle', kept: false });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  await speakFor(5_000);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  press('Delete');
  await waitFor(() => expect(recordedFiles()).toEqual([]));
  expect(voiceKeys()).toEqual([]);
});

test('cancelling while it becomes text leaves the draft alone', async () => {
  await openSession();
  await speakFor(minute);
  press(stopButton);
  await screen.findByText('Turning it into text…');
  press('Cancel the recording');
  await agents.wait(20_000);
  expect(field()).toHaveDisplayValue('');
  expect(recordedFiles()).toEqual([]);
});

test('a refused microphone is explained, and nothing is recorded', async () => {
  microphone.answers = false;
  await openSession();
  press(microphoneButton);
  expect(await screen.findByText(/asked again/)).toBeOnTheScreen();
  expect(recordedFiles()).toEqual([]);
  microphone.answers = true;
  await startSpeaking();
  expect(microphone.asked).toBe(2);
});

test('a microphone that is refused for good leads to the settings', async () => {
  const openSettings = jest.spyOn(Linking, 'openSettings').mockResolvedValue();
  microphone.answers = false;
  microphone.mayAskAgain = false;
  await openSession();
  press(microphoneButton);
  fireEvent.press(await screen.findByRole('button', { name: 'Open settings' }));
  expect(openSettings).toHaveBeenCalledTimes(1);
  expect(voiceKeys()).toEqual([]);
});

test('a microphone that does not start says so', async () => {
  microphone.isTaken = true;
  await openSession();
  press(microphoneButton);
  expect(await screen.findByText('The microphone did not start')).toBeOnTheScreen();
  expect(voiceKeys()).toEqual([]);
  expect(button(microphoneButton)).toBeEnabled();
});

test('an empty recording is not kept', async () => {
  microphone.isDead = true;
  await openSession();
  await startSpeaking();
  press(stopButton);
  expect(await screen.findByText('Nothing was recorded')).toBeOnTheScreen();
  expect(recordedFiles()).toEqual([]);
});

test.each([
  ['before Android 13', () => runOnAndroid(32)],
  ['without a recognizer of its own', () => Object.assign(recognizer, { isOnDevice: false })],
])('a phone %s points to the keyboard and never asks for the microphone', async (_, prepare) => {
  prepare();
  await openSession();
  press(microphoneButton);
  expect(await screen.findByText(/microphone of your keyboard/)).toBeOnTheScreen();
  expect(microphone.asked).toBe(0);
  press('OK');
  await waitFor(() =>
    expect(screen.queryByText(/microphone of your keyboard/)).not.toBeOnTheScreen(),
  );
});

test('a phone without English offers to get it, then records', async () => {
  recognizer.installed = ['de-DE'];
  await openSession();
  press(microphoneButton);
  fireEvent.press(await screen.findByRole('button', { name: 'Get English' }));
  expect(await screen.findByText('English is on this phone now')).toBeOnTheScreen();
  await speakFor(5_000);
  press(stopButton);
  await comesAfterwards('Hello.');
});

test('English that did not arrive is said', async () => {
  recognizer.installed = [];
  recognizer.download = 'fails';
  await openSession();
  press(microphoneButton);
  fireEvent.press(await screen.findByRole('button', { name: 'Get English' }));
  expect(await screen.findByText('English did not arrive')).toBeOnTheScreen();
  expect(button('Get English')).toBeEnabled();
});

test('a phone that does not answer about its languages records all the same', async () => {
  recognizer.answersAboutLanguages = false;
  await openSession();
  press(microphoneButton);
  await agents.wait(3_500);
  expect(button(stopButton)).toBeEnabled();
});

test('English that is missing only afterwards keeps the recording', async () => {
  recognizer.answers = [{ error: 'language-not-supported' }];
  await openSession();
  await speakFor(5_000);
  press(stopButton);
  fireEvent.press(await screen.findByRole('button', { name: 'Get English' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Try again' }));
  await comesAfterwards('Hello.');
});
