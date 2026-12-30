import { requireNativeModule, type NativeModule } from 'expo';

import type { Aloud, EndOfReading } from './aloud';

declare class AloudModule extends NativeModule {
  readAloud(number: number, language: string, pieces: readonly string[]): Promise<EndOfReading>;
  stopReading(upTo: number): void;
  openVoiceSettings(): boolean;
}

const module = requireNativeModule<AloudModule>('TsynapseAloud');
let last = 0;

export const aloud: Aloud = {
  read: (language, pieces) => {
    last += 1;
    return module.readAloud(last, language, pieces);
  },
  stop: () => module.stopReading(last),
  openVoiceSettings: () => module.openVoiceSettings(),
};
