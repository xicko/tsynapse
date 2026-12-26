import type { NativeIntent } from 'expo-router';

import { closeSheets } from '@/navigation/close-sheets';

export const redirectSystemPath: NativeIntent['redirectSystemPath'] = ({ path, initial }) =>
  initial ? path : closeSheets().then(() => path);
