import {
  ExpoSpeechRecognitionModule,
  type ExpoSpeechRecognitionErrorCode,
} from 'expo-speech-recognition';
import { Platform } from 'react-native';

import { RecognitionError } from './recognition-error';
import { bitsPerSecond, fileOf } from './recording-files';
import type { Readiness, Trouble } from './types';

const english = 'en-US';
const firstWithSegments = 33;
const answersWithin = 3_000;
const pcm16 = 2;
const leastMillisPerSecond = 80;
const patience = 30_000;
const endsWithin = 2_000;

const spoken = {
  lang: english,
  interimResults: false,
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

export function recognize(name: string, signal: AbortSignal): Promise<string> {
  const { uri, size } = fileOf(name);
  const seconds = (size * 8) / bitsPerSecond;
  const startedAt = performance.now();
  const said: string[] = [];
  let trouble: Trouble | undefined;

  return new Promise((resolve, reject) => {
    const timers = new Set<ReturnType<typeof setTimeout>>();
    const wait = (duration: number, then: () => void) => timers.add(setTimeout(then, duration));

    const finish = () => {
      for (const listener of listeners) listener.remove();
      for (const timer of timers) clearTimeout(timer);
      signal.removeEventListener('abort', giveUp);
      const text = said.join(' ');
      const isEarly = performance.now() - startedAt < seconds * leastMillisPerSecond;
      if (trouble && !(trouble === 'wordless' && text)) reject(new RecognitionError(trouble));
      else if (text === '') reject(new RecognitionError('wordless'));
      else if (isEarly) reject(new RecognitionError('cut'));
      else resolve(text);
    };
    const giveUp = () => {
      trouble = 'failed';
      wait(endsWithin, finish);
      ExpoSpeechRecognitionModule.abort();
    };

    const listeners = [
      ExpoSpeechRecognitionModule.addListener('result', ({ results, isFinal }) => {
        const words = results[0]?.transcript.trim();
        if (isFinal && words) said.push(words);
      }),
      ExpoSpeechRecognitionModule.addListener('error', ({ error }) => {
        trouble ??= troubles[error] ?? 'failed';
      }),
      ExpoSpeechRecognitionModule.addListener('end', finish),
    ];
    signal.addEventListener('abort', giveUp);
    wait(patience + seconds * 1_000, giveUp);
    try {
      ExpoSpeechRecognitionModule.start({ ...spoken, audioSource: { ...sound, uri } });
    } catch {
      trouble = 'failed';
      finish();
    }
  });
}
