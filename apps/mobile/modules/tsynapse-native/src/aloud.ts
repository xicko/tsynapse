export type EndOfReading = 'done' | 'stopped' | 'no_voice' | 'sound_in_use' | 'failed';

export type Aloud = {
  readonly read: (language: string, pieces: readonly string[]) => Promise<EndOfReading>;
  readonly stop: () => void;
  readonly openVoiceSettings: () => boolean;
};
