import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { savedDrafts } from '@/drafts/draft-store';

import { microphone, recordedFiles } from '../testing/fake-microphone';
import { hearLive, recognizer } from '../testing/fake-recognizer';
import { installVoicePage, minute, press, stopButton, voiceKeys } from '../testing/voice-page';

jest.mock('expo-audio', () => jest.requireActual<object>('../testing/fake-microphone'));
jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('../testing/fake-recognizer'),
);
jest.mock('./on-device/engine', () => jest.requireActual<object>('./on-device/engine.android.ts'));

const { agents, hub, closeApp } = installVoicePage();

const question = () => screen.getByLabelText('Your question');
const prompt = () => screen.getByLabelText('What should it do?');
const started = () => hub.countOf('post', '/agent-sessions');

async function speakInto(label: string, duration: number) {
  press(label);
  await screen.findByRole('button', { name: stopButton });
  await agents.wait(duration);
}

async function openBox() {
  await agents.open('/agents');
  fireEvent.press(await screen.findByRole('button', { name: 'Ask anything' }));
}

beforeEach(() => {
  hub.answer('get', '/agent-question-choices', {
    items: [{ nodeId: 'desk', provider: 'claude', left: 62, effort: 'low', reason: 'it has room' }],
    obstacles: [],
  });
});

test('a spoken question shows its words, outlasts every pause and waits for Ask', async () => {
  recognizer.answers = [{ segments: ['Is the desktop', 'on?'] }];
  await openBox();
  await speakInto('Speak a question', 3_000);
  act(() => hearLive('Is the desktop'));
  expect(screen.getByText('Is the desktop')).toBeOnTheScreen();
  await agents.wait(5 * minute);
  expect(microphone.running).toBeDefined();
  press(stopButton);
  await agents.wait(minute);
  await waitFor(() => expect(question()).toHaveDisplayValue('Is the desktop on?'));
  expect([recordedFiles(), voiceKeys(), started()]).toEqual([[], [], 0]);
});

test('closing the box keeps what was said, and says so', async () => {
  recognizer.answers = [{ segments: ['Is the desktop on?'] }];
  await openBox();
  await speakInto('Speak a question', 3_000);
  press('Close the question');
  await agents.wait(1_000);
  expect(microphone.running).toBeUndefined();
  expect(screen.getByText('What you said is still here')).toBeOnTheScreen();
  press('Go on with your question');
  fireEvent.press(await screen.findByRole('button', { name: 'Turn into text' }));
  await agents.wait(minute);
  await waitFor(() => expect(question()).toHaveDisplayValue('Is the desktop on?'));
  expect([recordedFiles(), started()]).toEqual([[], 0]);
});

test('a spoken first prompt joins the one of an earlier session', async () => {
  recognizer.answers = [{ segments: ['and run the tests'] }];
  const session = agents.session({ prompt: 'Fix the checkout', state: 'stopped' });
  await agents.open(`/agents/start?from=${session.id}`);
  await screen.findByLabelText('What should it do?');
  await speakInto('Speak what it should do', 3_000);
  await closeApp();
  await agents.open(`/agents/start?from=${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: 'Turn into text' }));
  await agents.wait(minute);
  await waitFor(() => expect(prompt()).toHaveDisplayValue('Fix the checkout and run the tests'));
  expect(Object.values(savedDrafts())).toEqual(['Fix the checkout and run the tests']);
  expect(started()).toBe(0);
});
