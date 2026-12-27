import type { X } from '@tamagui/lucide-icons';

import { SheetManager } from '../sheets';
import type { PictureName } from '../theme/pictures';

export const sheetId = 'confirm-sheet';

export type ConfirmRequest = {
  readonly title: string;
  readonly message: string;
  readonly confirmLabel: string;
  readonly icon: PictureName;
  readonly because: 'lost' | 'access' | 'outside';
  readonly instead?: {
    readonly label: string;
    readonly icon: typeof X;
    readonly onPress: () => void;
  };
};

export async function confirm(request: ConfirmRequest): Promise<boolean> {
  const answer = await SheetManager.show(sheetId, { payload: request });
  return answer === request;
}
