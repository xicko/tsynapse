import type { EndOfReading } from 'tsynapse-native';

export type SpeechEngine = {
  readonly hasVoice: () => boolean;
  readonly onVoices: (listener: () => void) => () => void;
  readonly read: (language: string, pieces: readonly string[]) => Promise<EndOfReading>;
  readonly stop: () => void;
  readonly endsInBackground: boolean;
  readonly openSettings?: () => void;
};
