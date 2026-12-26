import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { AppState, Platform } from 'react-native';

import { storage } from '@/storage/storage';
import { installFakeAppState } from '@/testing/fake-app-state';

import { useLiveStore } from '../voice/live-store';
import { savedRecordings, useRecordingStore } from '../voice/recording-store';

import { installFakeAgents } from './fake-agents';
import { microphone, recordedFiles, resetMicrophone } from './fake-microphone';
import { resetRecognizer } from './fake-recognizer';

export const minute = 60_000;
export const microphoneButton = 'Speak a message';
export const stopButton = 'Stop the recording';

export const runOnAndroid = (level: number) =>
  jest.spyOn(Platform, 'Version', 'get').mockReturnValue(level);

export const button = (name: string | RegExp) => screen.getByRole('button', { name });
export const press = (name: string | RegExp) => fireEvent.press(button(name));
export const field = () => screen.getByLabelText('Message to the agent');
export const voiceKeys = () => storage.getAllKeys().filter((key) => key.startsWith('voice/'));

export function installVoicePage() {
  const agents = installFakeAgents();
  const { hub } = agents;
  const appState = installFakeAppState();

  beforeEach(() => {
    resetMicrophone();
    resetRecognizer();
    runOnAndroid(33);
    AppState.currentState = 'active';
  });
  afterEach(() => agents.wait(0));

  const sent = () => hub.requests.filter(({ method }) => method === 'POST');

  const openSession = async () => {
    const session = agents.session({ state: 'idle' });
    await agents.open(`/agents/${session.id}`);
    await screen.findByLabelText('Message to the agent');
    return session;
  };

  const startSpeaking = async () => {
    press(microphoneButton);
    await screen.findByRole('button', { name: stopButton });
  };

  const speakFor = async (duration: number) => {
    await startSpeaking();
    await agents.wait(duration);
  };

  const comesAfterwards = async (text: string) => {
    await waitFor(() => expect(field()).toHaveDisplayValue(text));
    expect(recordedFiles()).toEqual([]);
    expect(voiceKeys()).toEqual([]);
    expect(sent()).toEqual([]);
  };

  const closeApp = async () => {
    const kept = voiceKeys().map((key) => [key, storage.getString(key) ?? ''] as const);
    microphone.running?.save();
    screen.unmount();
    await agents.wait(0);
    for (const [key, value] of kept) storage.set(key, value);
    useRecordingStore.setState({ byDraft: savedRecordings(), doing: {}, seconds: {}, notes: {} });
    useLiveStore.setState(useLiveStore.getInitialState(), true);
  };

  return {
    agents,
    hub,
    appState,
    sent,
    openSession,
    startSpeaking,
    speakFor,
    comesAfterwards,
    closeApp,
  };
}
