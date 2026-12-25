import { SheetManager } from 'react-native-actions-sheet';

import type { Answer } from './fork-queries';

export function openFork({ sessionId, sequence }: Answer): void {
  void SheetManager.show('fork-sheet', { payload: { sessionId, sequence } });
}
