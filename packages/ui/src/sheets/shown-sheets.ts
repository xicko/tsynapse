import { getSheetStack, SheetManager } from 'react-native-actions-sheet';

export const framedSheets = (): readonly { readonly id: string }[] => getSheetStack();

export const showSheet = (id: string, payload: unknown): Promise<unknown> =>
  SheetManager.show(id, { payload: payload as never });

export const hideSheet = (id: string, answer: unknown): Promise<unknown> =>
  SheetManager.hide(id, { payload: answer as never });
