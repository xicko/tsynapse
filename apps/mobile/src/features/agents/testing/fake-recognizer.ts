import { File } from 'expo-file-system';
import type { ExpoSpeechRecognitionOptions } from 'expo-speech-recognition';

type Events = {
  readonly result: { readonly results: readonly { transcript: string }[]; isFinal: boolean };
  readonly error: { readonly error: string };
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
const listeners = new Map<string, Set<Listener>>();
let timer: ReturnType<typeof setTimeout> | undefined;

export const recognizer = {
  isOnDevice: true,
  locales: ['en-US', 'de-DE'] as readonly string[],
  installed: ['en-US'] as readonly string[],
  answersAboutLanguages: true,
  download: 'download_success' as 'download_success' | 'download_scheduled' | 'fails',
  answers: [] as Answer[],
  started: [] as ExpoSpeechRecognitionOptions[],
};

function emit<Name extends keyof Events>(name: Name, event: Events[Name]): void {
  for (const listener of listeners.get(name) ?? []) listener(event as never);
}

function finish({ segments = [], error }: Answer): void {
  for (const transcript of segments) emit('result', { results: [{ transcript }], isFinal: true });
  if (error) emit('error', { error });
  emit('end', null);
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
    recognizer.started.push(options);
    const answer = recognizer.answers.shift() ?? { segments: ['Hello.'] };
    if (answer.neverEnds) return;
    const seconds = new File(options.audioSource?.uri ?? '').size / bytesPerSecond;
    timer = setTimeout(() => finish(answer), answer.after ?? seconds * millisPerSecond);
  },
  abort() {
    clearTimeout(timer);
    setTimeout(() => finish({ error: 'aborted' }), 0);
  },
};

export function resetRecognizer(): void {
  clearTimeout(timer);
  listeners.clear();
  Object.assign(recognizer, {
    isOnDevice: true,
    locales: ['en-US', 'de-DE'],
    installed: ['en-US'],
    answersAboutLanguages: true,
    download: 'download_success',
    answers: [],
    started: [],
  });
}
