import { getSheetStack, SheetManager, type Sheets } from 'react-native-actions-sheet';

import { closeSheets } from '@/navigation/close-sheets';

export async function openSheet<Id extends keyof Sheets>(
  id: Id,
  payload?: Sheets[Id]['payload'],
): Promise<Sheets[Id]['returnValue']> {
  if (getSheetStack().length > 0) await closeSheets();
  return SheetManager.show(id, payload === undefined ? {} : { payload });
}
