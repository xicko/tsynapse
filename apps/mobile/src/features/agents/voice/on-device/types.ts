export type Readiness = 'ready' | 'needs_english' | 'impossible';
export type MicrophoneAnswer = 'granted' | 'refused' | 'blocked';
export type Trouble = 'wordless' | 'cut' | 'busy' | 'no_english' | 'failed';

export type Heard = { readonly millis: number; readonly loudness: number };

export type Microphone = {
  readonly hear: () => Heard;
  readonly stop: () => Promise<void>;
};

export type Listening = {
  readonly ended: Promise<'settled' | 'cut'>;
  readonly settle: () => void;
  readonly abort: () => void;
};

export type VoiceEngine = {
  readonly readiness: () => Promise<Readiness>;
  readonly getEnglish: () => Promise<'ready' | 'later'>;
  readonly askForMicrophone: () => Promise<MicrophoneAnswer>;
  readonly record: (name: string, onBroken: () => void) => Promise<Microphone>;
  readonly listen: (onWords: (words: string, areSettled: boolean) => void) => Listening;
  readonly recognize: (name: string, signal: AbortSignal) => Promise<string>;
  readonly keepAwake: (during: 'recording' | 'recognizing', awake: boolean) => void;
  readonly names: () => readonly string[];
  readonly holdsSound: (name: string) => boolean;
  readonly remove: (name: string) => void;
};
