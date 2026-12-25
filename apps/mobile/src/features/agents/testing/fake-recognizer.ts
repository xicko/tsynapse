import { act } from '@testing-library/react-native';
import { File } from 'expo-file-system';
import type { ExpoSpeechRecognitionOptions } from 'expo-speech-recognition';

type Events = {
  readonly audiostart: { readonly uri: null; readonly timestamp: number };
  readonly result: { readonly results: readonly { transcript: string }[]; isFinal: boolean };
  readonly error: { readonly error: string; readonly code: number };
  readonly end: null;
};
type Listener = (event: never) => void;
type Answer = {
  readonly segments?: readonly string[];
  readonly error?: string;
  readonly after?: number;
  readonly neverEnds?: boolean;
};

const bytesPerSecond = 8_000;
const millisPerSecond = 110;
const clientError = 5;
const listeners = new Map<string, Set<Listener>>();
let session: 'file' | 'live' | undefined;
let starts = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

export const recognizer = {
  isOnDevice: true,
  locales: ['en-US', 'de-DE'] as readonly string[],
  installed: ['en-US'] as readonly string[],
  answersAboutLanguages: true,
  download: 'download_success' as 'download_success' | 'download_scheduled' | 'fails',
  answers: [] as Answer[],
  started: [] as ExpoSpeechRecognitionOptions[],
  listened: [] as ExpoSpeechRecognitionOptions[],
  startError: undefined as string | undefined,
  liveError: undefined as string | undefined,
  liveSettles: { words: '', after: 300 },
  hangs: false,
  late: [] as string[],
  events: [] as string[],
};

function emit<Name extends keyof Events>(name: Name, event: Events[Name]): void {
  for (const listener of listeners.get(name) ?? []) listener(event as never);
}

const post = (work: () => void) => setTimeout(work, 0);

function say(transcript: string, isFinal: boolean): void {
  emit('result', { results: [{ transcript }], isFinal });
}

function end(): void {
  if (session) recognizer.events.push(`${session} ends`);
  session = undefined;
  emit('end', null);
}

function finish({ segments = [], error }: Answer): void {
  for (const transcript of segments) say(transcript, true);
  if (error) emit('error', { error, code: clientError });
  end();
}

function begin(kind: 'file' | 'live'): void {
  if (session) recognizer.events.push(`${session} is destroyed`);
  clearTimeout(timer);
  session = kind;
  recognizer.events.push(`${kind} starts`);
  emit('audiostart', { uri: null, timestamp: Date.now() });
}

function startLive(): void {
  begin('live');
  const { liveError } = recognizer;
  if (liveError) post(() => finish({ error: liveError }));
}

function startFile(uri: string, answer: Answer): void {
  begin('file');
  if (answer.neverEnds) return;
  const seconds = new File(uri).size / bytesPerSecond;
  timer = setTimeout(() => finish(answer), answer.after ?? seconds * millisPerSecond);
}

function emitLateEvents(): void {
  for (const transcript of recognizer.late.splice(0)) {
    say(transcript, true);
    emit('error', { error: 'aborted', code: -1 });
    emit('end', null);
  }
}

export const ExpoSpeechRecognitionModule = {
  addListener(name: string, listener: Listener) {
    const known = listeners.get(name) ?? new Set();
    listeners.set(name, known.add(listener));
    return { remove: () => known.delete(listener) };
  },
  supportsOnDeviceRecognition: () => recognizer.isOnDevice,
  getSupportedLocales: () =>
    recognizer.answersAboutLanguages
      ? Promise.resolve({ locales: recognizer.locales, installedLocales: recognizer.installed })
      : new Promise(() => undefined),
  androidTriggerOfflineModelDownload: ({ locale }: { readonly locale: string }) => {
    const { download } = recognizer;
    if (download === 'fails') return Promise.reject(new Error('No connection'));
    if (download === 'download_success') recognizer.installed = [locale];
    return Promise.resolve({ status: download, message: '' });
  },
  start(options: ExpoSpeechRecognitionOptions) {
    const { audioSource } = options;
    const start = (starts += 1);
    (audioSource ? recognizer.started : recognizer.listened).push(options);
    const answer = audioSource && (recognizer.answers.shift() ?? { segments: ['Hello.'] });
    post(() => {
      if (start !== starts) return;
      if (recognizer.startError) {
        emit('error', { error: recognizer.startError, code: -1 });
        post(end);
        return;
      }
      if (answer) emitLateEvents();
      if (answer) startFile(audioSource.uri, answer);
      else startLive();
    });
  },
  stop() {
    post(() => {
      const { words, after } = recognizer.liveSettles;
      timer = setTimeout(() => finish({ segments: words ? [words] : [] }), after);
    });
  },
  abort() {
    starts += 1;
    clearTimeout(timer);
    if (recognizer.hangs) return;
    post(() => emit('error', { error: 'aborted', code: -1 }));
    post(end);
  },
};

export const isListening = () => session === 'live';

export function hearLive(words: string, { areSettled = false } = {}): void {
  if (!isListening()) throw new Error('Nothing listens');
  act(() => say(words, areSettled));
}

export function endLive(error?: string): void {
  if (!isListening()) throw new Error('Nothing listens');
  act(() => finish(error ? { error } : {}));
}

export function resetRecognizer(): void {
  clearTimeout(timer);
  listeners.clear();
  session = undefined;
  starts += 1;
  Object.assign(recognizer, {
    isOnDevice: true,
    locales: ['en-US', 'de-DE'],
    installed: ['en-US'],
    answersAboutLanguages: true,
    download: 'download_success',
    answers: [],
    started: [],
    listened: [],
    startError: undefined,
    liveError: undefined,
    liveSettles: { words: '', after: 300 },
    hangs: false,
    late: [],
    events: [],
  });
}
