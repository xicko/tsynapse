import { SheetManager } from 'react-native-actions-sheet';

import type { ChosenFile } from './on-device/types';

export function openUploadSheet(files: readonly ChosenFile[] = [], targetId?: string): void {
  void SheetManager.show('upload-sheet', { payload: { files, targetId } });
}
