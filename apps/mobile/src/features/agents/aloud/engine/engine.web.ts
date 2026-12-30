import type { EndOfReading } from 'tsynapse-native';

import type { SpeechEngine } from './types';

const speech = 'speechSynthesis' in globalThis ? globalThis.speechSynthesis : undefined;

const primary = (tag: string) => tag.toLowerCase().split(/[-_]/)[0];
const onDevice = () => speech?.getVoices().filter(({ localService }) => localService) ?? [];

function voiceFor(language: string): SpeechSynthesisVoice | undefined {
  const voices = onDevice().filter(({ lang }) => primary(lang) === language);
  const home = navigator.languages.find((tag) => primary(tag) === language)?.toLowerCase();
  return (
    voices.find((voice) => voice.default) ??
    voices.find(({ lang }) => lang.toLowerCase().replace('_', '-') === home) ??
    voices[0]
  );
}

function say(
  synthesis: SpeechSynthesis,
  voice: SpeechSynthesisVoice,
  piece: string,
): Promise<EndOfReading> {
  return new Promise((resolve) => {
    const utterance = new SpeechSynthesisUtterance(piece);
    utterance.voice = voice;
    utterance.lang = voice.lang;
    utterance.onend = () => resolve('done');
    utterance.onerror = ({ error }) =>
      resolve(error === 'canceled' || error === 'interrupted' ? 'stopped' : 'failed');
    synthesis.speak(utterance);
  });
}

let latest = 0;

function stop(): void {
  latest += 1;
  speech?.cancel();
}

async function read(language: string, pieces: readonly string[]): Promise<EndOfReading> {
  const voice = voiceFor(language);
  if (!speech || !voice) return 'no_voice';
  latest += 1;
  const turn = latest;
  globalThis.addEventListener('pagehide', stop);
  try {
    for (const piece of pieces) {
      const ending = await say(speech, voice, piece);
      if (turn !== latest) return 'stopped';
      if (ending !== 'done') return ending;
    }
    return 'done';
  } finally {
    globalThis.removeEventListener('pagehide', stop);
  }
}

export const engine: SpeechEngine | undefined = speech && {
  hasVoice: () => onDevice().length > 0,
  onVoices: (listener) => {
    speech.addEventListener('voiceschanged', listener);
    return () => speech.removeEventListener('voiceschanged', listener);
  },
  read,
  stop,
  endsInBackground: false,
};
