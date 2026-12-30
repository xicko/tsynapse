import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { getLocales } from 'expo-localization';
import { AppState } from 'react-native';
import type { EndOfReading } from 'tsynapse-native';
import { create } from 'zustand';

import { chosenLanguage } from '@/language/language';
import { isLocked, useLockStore } from '@/lock/lock-store';

import { parseBlocks } from '../text/markdown/parse-blocks';

import { engine } from './engine/engine';
import type { SpeechEngine } from './engine/types';
import { languageOfText } from './language-of-text';
import { proseOf, spokenPieces } from './spoken-text';

export type Answer = { readonly sessionId: string; readonly sequence: number };
type Reading = { readonly sessionId: string; readonly name: string };

export const nameOf = ({ sessionId, sequence }: Answer) => `${sessionId}/${sequence}`;

export const useReadingStore = create<{ readonly reading: Reading | undefined }>(() => ({
  reading: undefined,
}));

const isStillWanted = (reading: Reading) => useReadingStore.getState().reading === reading;

export function stopReading(): void {
  if (!useReadingStore.getState().reading) return;
  useReadingStore.setState({ reading: undefined });
  engine?.stop();
}

export function stopReadingOf(sessionId: string): void {
  if (useReadingStore.getState().reading?.sessionId === sessionId) stopReading();
}

function stopWhenAway({ endsInBackground }: SpeechEngine): () => void {
  const watch = AppState.addEventListener('change', (state) => {
    if (state === 'background' && endsInBackground) stopReading();
  });
  const unlock = useLockStore.subscribe((state) => {
    if (isLocked(state)) stopReading();
  });
  return () => {
    watch.remove();
    unlock();
  };
}

function expectedLanguages(): readonly string[] {
  const ofDevice = getLocales().flatMap(({ languageCode }) => languageCode ?? []);
  return [chosenLanguage(), ...ofDevice, 'en', 'ru'];
}

function tell(ending: EndOfReading, { openSettings }: SpeechEngine): void {
  const settings = openSettings && {
    action: { label: t`Open settings`, onPress: openSettings },
  };
  switch (ending) {
    case 'no_voice':
      showToast({
        title: t`No voice on this device speaks the language of this answer`,
        tone: 'warning',
        ...settings,
      });
      return;
    case 'sound_in_use':
      showToast({ title: t`A call or another app is using the sound`, tone: 'warning' });
      return;
    case 'failed':
      showToast({
        title: t`Could not read this answer aloud`,
        message: t`Try again.`,
        tone: 'error',
        ...settings,
      });
      return;
    case 'done':
    case 'stopped':
  }
}

async function read(voice: SpeechEngine, reading: Reading, text: string): Promise<EndOfReading> {
  const blocks = parseBlocks(text);
  const language = await languageOfText(proseOf(blocks), expectedLanguages());
  if (!isStillWanted(reading)) return 'stopped';
  if (language === undefined) return 'no_voice';
  return voice.read(language, spokenPieces(blocks, language));
}

export async function readAloud(answer: Answer, text: string): Promise<void> {
  if (!engine) return;
  stopReading();
  const reading = { sessionId: answer.sessionId, name: nameOf(answer) };
  useReadingStore.setState({ reading });
  const stopWatching = stopWhenAway(engine);
  let ending: EndOfReading;
  try {
    ending = await read(engine, reading, text);
  } catch {
    ending = 'failed';
  } finally {
    stopWatching();
  }
  if (!isStillWanted(reading)) return;
  useReadingStore.setState({ reading: undefined });
  tell(ending, engine);
}
