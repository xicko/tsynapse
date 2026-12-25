import { activateKeepAwakeAsync, deactivateKeepAwake } from 'expo-keep-awake';

import { askForMicrophone, record } from './microphone';
import { holdsSound, names, remove } from './recording-files';
import { getEnglish, listen, readiness, recognize } from './recognizer';
import type { VoiceEngine } from './types';

export const engine: VoiceEngine | undefined = {
  readiness,
  getEnglish,
  askForMicrophone,
  record,
  listen,
  recognize,
  keepAwake: (during, awake) => {
    const tag = `voice-${during}`;
    const change = awake ? activateKeepAwakeAsync(tag) : deactivateKeepAwake(tag);
    change.catch(() => undefined);
  },
  names,
  holdsSound,
  remove,
};
