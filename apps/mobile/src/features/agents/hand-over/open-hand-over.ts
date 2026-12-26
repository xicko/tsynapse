import type { AgentHandOverRule } from '@tsynapse/api';
import { SheetManager, type SheetDefinition } from '@tsynapse/ui/sheets';

export const handOverSheetId = 'hand-over-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'hand-over-sheet': SheetDefinition<{ payload: { readonly rule: AgentHandOverRule } }>;
  }
}

export function openHandOver(rule: AgentHandOverRule): void {
  void openSheet(handOverSheetId, { rule });
}
