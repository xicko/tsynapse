import {
  ExpoSpeechRecognitionModule,
  type ExpoSpeechRecognitionErrorCode,
} from 'expo-speech-recognition';
import { Platform } from 'react-native';

import { RecognitionError } from './recognition-error';
import { bitsPerSecond, fileOf, removeEmptySounds } from './recording-files';
import { openSession } from './session';
import type { Listening, Readiness, Trouble } from './types';

const english = 'en-US';
const firstWithSegments = 33;
const answersWithin = 3_000;
const pcm16 = 2;
const leastMillisPerSecond = 80;
const patience = 30_000;
const settlesWithin = 1_500;

const spoken = {
  lang: english,
  maxAlternatives: 1,
  requiresOnDeviceRecognition: true,
  addsPunctuation: true,
} as const;

const sound = {
  audioChannels: 1,
  audioEncoding: pcm16,
  sampleRate: 16_000,
  chunkDelayMillis: 15,
} as const;

const troubles: Partial<Record<ExpoSpeechRecognitionErrorCode, Trouble>> = {
  'no-speech': 'wordless',
  'speech-timeout': 'wordless',
  busy: 'busy',
  'too-many-requests': 'busy',
  'language-not-supported': 'no_english',
};

const troubleOf = (code: ExpoSpeechRecognitionErrorCode) => troubles[code] ?? 'failed';

const isEnglish = (locale: string) => locale.replace('_', '-') === english;

async function installedLanguages(): Promise<readonly string[] | undefined> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const tooLate = new Promise<undefined>((resolve) => {
    timer = setTimeout(() => resolve(undefined), answersWithin);
  });
  try {
    const { locales, installedLocales } = (await Promise.race([
      ExpoSpeechRecognitionModule.getSupportedLocales({}),
      tooLate,
    ])) ?? { locales: [], installedLocales: [] };
    return locales.length + installedLocales.length > 0 ? installedLocales : undefined;
  } catch {
    return undefined;
  } finally {
    clearTimeout(timer);
  }
}

export async function readiness(): Promise<Readiness> {
  if (Number(Platform.Version) < firstWithSegments) return 'impossible';
  if (!ExpoSpeechRecognitionModule.supportsOnDeviceRecognition()) return 'impossible';
  const installed = await installedLanguages();
  return installed === undefined || installed.some(isEnglish) ? 'ready' : 'needs_english';
}

export async function getEnglish(): Promise<'ready' | 'later'> {
  const { status } = await ExpoSpeechRecognitionModule.androidTriggerOfflineModelDownload({
    locale: english,
  });
  return status === 'download_success' ? 'ready' : 'later';
}

export async function recognize(name: string, signal: AbortSignal): Promise<string> {
  const { uri, size } = fileOf(name);
  const seconds = (size * 8) / bitsPerSecond;
  const startedAt = performance.now();
  const said: string[] = [];
  const session = openSession(
    { ...spoken, interimResults: false, audioSource: { ...sound, uri } },
    (words, areSettled) => {
      if (areSettled) said.push(words);
    },
  );
  const timer = setTimeout(session.abort, patience + seconds * 1_000);
  signal.addEventListener('abort', session.abort);
  const failure = await session.ended;
  clearTimeout(timer);
  signal.removeEventListener('abort', session.abort);

  const text = said.join(' ');
  const trouble = failure && troubleOf(failure);
  if (trouble && !(trouble === 'wordless' && text)) throw new RecognitionError(trouble);
  if (text === '') throw new RecognitionError('wordless');
  const isEarly = performance.now() - startedAt < seconds * leastMillisPerSecond;
  if (isEarly) throw new RecognitionError('cut');
  return text;
}

export function listen(onWords: (words: string, areSettled: boolean) => void): Listening {
  const session = openSession({ ...spoken, interimResults: true, continuous: true }, onWords);
  let limit: ReturnType<typeof setTimeout> | undefined;
  return {
    ended: session.ended.then((failure) => {
      clearTimeout(limit);
      removeEmptySounds();
      return failure === undefined || troubleOf(failure) === 'wordless' ? 'settled' : 'cut';
    }),
    settle: () => {
      session.stop();
      limit = setTimeout(session.abort, settlesWithin);
    },
    abort: session.abort,
  };
}
