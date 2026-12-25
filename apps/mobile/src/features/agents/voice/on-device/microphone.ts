import {
  AudioModule,
  getRecordingPermissionsAsync,
  requestRecordingPermissionsAsync,
  type RecordingOptions,
  type RecordingOptionsAndroid,
} from 'expo-audio';

import { bitsPerSecond, endInSilence, extension } from './recording-files';
import type { Microphone, MicrophoneAnswer } from './types';

const audio = AudioModule;
const nothing = -160;

const format: Partial<RecordingOptions> & RecordingOptionsAndroid = {
  directory: 'document',
  extension,
  sampleRate: 16_000,
  numberOfChannels: 1,
  bitRate: bitsPerSecond,
  isMeteringEnabled: true,
  outputFormat: 'aac_adts',
  audioEncoder: 'aac',
  audioSource: 'voice_recognition',
};

export async function askForMicrophone(): Promise<MicrophoneAnswer> {
  const before = await getRecordingPermissionsAsync();
  if (before.granted) return 'granted';
  const { granted, canAskAgain } = await requestRecordingPermissionsAsync();
  if (granted) return 'granted';
  return canAskAgain ? 'refused' : 'blocked';
}

export async function record(name: string, onBroken: () => void): Promise<Microphone> {
  const recorder = new audio.AudioRecorder({ ...format, fileName: name });
  const listener = recorder.addListener('recordingStatusUpdate', ({ hasError }) => {
    if (hasError) onBroken();
  });
  const release = () => {
    listener.remove();
    recorder.release();
  };
  try {
    await recorder.prepareToRecordAsync();
    recorder.record();
  } catch (cause) {
    release();
    throw cause;
  }
  return {
    hear: () => {
      const { durationMillis, metering = nothing } = recorder.getStatus();
      return { millis: durationMillis, loudness: metering };
    },
    stop: async () => {
      listener.remove();
      try {
        await recorder.stop();
        endInSilence(name);
      } finally {
        release();
      }
    },
  };
}
