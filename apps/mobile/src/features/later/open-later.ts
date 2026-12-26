import type { AgentPrompt, AgentSession, Job } from '@tsynapse/api';
import type { SheetDefinition } from 'react-native-actions-sheet';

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

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'later-sheet': SheetDefinition<{ payload: LaterRequest }>;
  }
}

export function openLater(request: LaterRequest): void {
  void openSheet(laterSheetId, request);
}
