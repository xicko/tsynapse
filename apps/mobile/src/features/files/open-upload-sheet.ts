import { SheetManager } from '@tsynapse/ui/sheets';

import type { ChosenFile } from './on-device/types';

export function openUploadSheet(files: readonly ChosenFile[] = [], targetId?: string): void {
  void openSheet('upload-sheet', { files, targetId });
}
