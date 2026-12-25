import { screen } from '@testing-library/react-native';

import { endLive, hearLive, recognizer } from '../testing/fake-recognizer';
import { installVoicePage, press, stopButton } from '../testing/voice-page';

jest.mock('expo-audio', () => jest.requireActual<object>('../testing/fake-microphone'));
jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('../testing/fake-recognizer'),
);
jest.mock('./on-device/engine', () => jest.requireActual<object>('./on-device/engine.android.ts'));
jest.mock('./which-text', () => ({ takesLiveText: () => true }));

const { agents, appState, openSession, speakFor, comesAfterwards } = installVoicePage();

test('whole live text is taken, and the file is not read', async () => {
  recognizer.liveSettles = { words: 'Then push.', after: 300 };
  await openSession();
  await speakFor(5_000);
  hearLive('Fix the test.', { areSettled: true });
  hearLive('then push');
  press(stopButton);
  await comesAfterwards('Fix the test. Then push.');
  expect(recognizer.started).toEqual([]);
});

const hearWords = () => hearLive('fix the test', { areSettled: true });

test.each<[string, () => void]>([
  [
    'the live session failed in the middle',
    () => {
      hearWords();
      endLive('network');
    },
  ],
  [
    'the last words do not settle in time',
    () => {
      hearWords();
      recognizer.liveSettles = { words: 'then push', after: 5_000 };
    },
  ],
  ['nothing was heard live', () => undefined],
])('the text comes from the file when %s', async (_, happens) => {
  await openSession();
  await speakFor(5_000);
  happens();
  await agents.wait(2_000);
  press(stopButton);
  await comesAfterwards('Hello.');
  expect(recognizer.started).toHaveLength(1);
});

test('the text comes from the files after a pause', async () => {
  recognizer.answers = [{ segments: ['Before.'] }, { segments: ['After.'] }];
  await openSession();
  await speakFor(5_000);
  hearLive('before', { areSettled: true });
  appState.change('background');
  await agents.wait(0);
  appState.change('active');
  press('Go on recording');
  await screen.findByRole('button', { name: stopButton });
  await agents.wait(5_000);
  hearLive('after', { areSettled: true });
  press(stopButton);
  await comesAfterwards('Before. After.');
});
