import { openSheet } from '@/sheets/open-sheet';

import type { Judged } from './opinion-queries';

export function openAskOpinion(judged: Judged): void {
  void openSheet('ask-opinion-sheet', judged);
}
