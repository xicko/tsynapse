import type { AgentPrompt, AgentSession, Job } from '@tsynapse/api';
import type { SheetDefinition } from '@tsynapse/ui/sheets';

import { openSheet } from '@/sheets/open-sheet';

export const laterSheetId = 'later-sheet';

export type LaterRequest =
  | {
      readonly kind: 'session';
      readonly session: AgentSession;
      readonly text: string;
      readonly onPlanned?: (text: string) => void;
    }
  | {
      readonly kind: 'start';
      readonly agent: AgentPrompt;
      readonly onPlanned: (text: string) => void;
    }
  | { readonly kind: 'job'; readonly job: Job };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'later-sheet': SheetDefinition<{ payload: LaterRequest }>;
  }
}

export function openLater(request: LaterRequest): void {
  void openSheet(laterSheetId, request);
}
