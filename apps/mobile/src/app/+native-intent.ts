import type { NativeIntent } from 'expo-router';

import { closeSheets } from '@/navigation/close-sheets';
import { endedWhileOpening } from '@/navigation/opening';

export const redirectSystemPath: NativeIntent['redirectSystemPath'] = ({ path, initial }) => {
  if (!initial) return closeSheets().then(() => path);
  return endedWhileOpening() ? '/devices' : path;
};
