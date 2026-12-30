import { activateKeepAwakeAsync, deactivateKeepAwake } from 'expo-keep-awake';
import { tsynapseNative } from 'tsynapse-native';

import { worksWithoutIt } from '@/hub/let-pass';

import type { SpeechEngine } from './types';

let readings = 0;

export const engine: SpeechEngine | undefined = {
  hasVoice: () => tsynapseNative.aloud !== null,
  onVoices: () => () => undefined,
  read: async (language, pieces) => {
    readings += 1;
    const tag = `reading-aloud-${readings}`;
    activateKeepAwakeAsync(tag).catch(worksWithoutIt);
    try {
      return (await tsynapseNative.aloud?.read(language, pieces)) ?? 'failed';
    } finally {
      deactivateKeepAwake(tag).catch(worksWithoutIt);
    }
  },
  stop: () => tsynapseNative.aloud?.stop(),
  endsInBackground: true,
  openSettings: () => tsynapseNative.aloud?.openVoiceSettings(),
};
