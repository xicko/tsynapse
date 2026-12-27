import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { AppState, Platform } from 'react-native';

import { recordedFiles, resetMicrophone } from '@/features/agents/testing/fake-microphone';
import { recognizer, resetRecognizer } from '@/features/agents/testing/fake-recognizer';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

jest.mock('expo-audio', () =>
  jest.requireActual<object>('@/features/agents/testing/fake-microphone'),
);
jest.mock('expo-speech-recognition', () =>
  jest.requireActual<object>('@/features/agents/testing/fake-recognizer'),
);
jest.mock('@/features/agents/voice/on-device/engine', () =>
  jest.requireActual<object>('@/features/agents/voice/on-device/engine.android.ts'),
);

const hub = installFakeHub();

const wait = (duration: number) => act(() => jest.advanceTimersByTimeAsync(duration));
const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));
const composer = () => screen.getByLabelText('Message');
const sent = () => hub.requests.filter(({ method }) => method === 'POST');

beforeEach(() => {
  resetMicrophone();
  resetRecognizer();
  jest.spyOn(Platform, 'Version', 'get').mockReturnValue(33);
  AppState.currentState = 'active';
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/notes', { items: [] });
});

test('a spoken note goes to the cursor, waits for Send and leaves no sound behind', async () => {
  recognizer.answers = [{ segments: ['and two breads'] }];
  await openApp(hub, '/message');
  fireEvent.changeText(composer(), 'Milk before six');
  fireEvent(composer(), 'selectionChange', { nativeEvent: { selection: { start: 4, end: 4 } } });
  await press('Speak a message');
  await screen.findByRole('button', { name: 'Stop the recording' });
  await wait(3_000);
  expect(recordedFiles()).toHaveLength(1);
  await press('Stop the recording');
  await wait(1_000);
  await waitFor(() => expect(composer()).toHaveDisplayValue('Milk and two breads before six'));
  expect(recordedFiles()).toEqual([]);
  expect(sent()).toEqual([]);

  hub.answer('post', '/notes', {
    id: 'n1',
    body: 'Milk and two breads before six',
    deviceId: 'phone',
    deviceName: 'phone.example.test',
    createdAt: '2026-01-02T03:04:05Z',
  });
  await press('Send');
  await waitFor(() => expect(sent()).toHaveLength(1));
  expect(sent()[0]?.body).toEqual({ body: 'Milk and two breads before six' });
  expect(composer()).toHaveDisplayValue('');
});
