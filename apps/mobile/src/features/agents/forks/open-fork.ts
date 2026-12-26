import { SheetManager } from '@tsynapse/ui/sheets';

import type { Answer } from './fork-queries';

export function openFork({ sessionId, sequence }: Answer): void {
  void openSheet('fork-sheet', { sessionId, sequence });
}
