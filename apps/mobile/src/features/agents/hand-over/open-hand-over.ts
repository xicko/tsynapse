import type { AgentHandOverRule } from '@tsynapse/api';
import type { SheetDefinition } from 'react-native-actions-sheet';

import { openSheet } from '@/sheets/open-sheet';

export const handOverSheetId = 'hand-over-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'hand-over-sheet': SheetDefinition<{ payload: { readonly rule: AgentHandOverRule } }>;
  }
}

export function openHandOver(rule: AgentHandOverRule): void {
  void openSheet(handOverSheetId, { rule });
}
