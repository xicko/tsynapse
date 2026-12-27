import { getSheetStack, SheetManager, type SheetDefinition } from 'react-native-actions-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    [id: string]: SheetDefinition<{ payload: unknown; returnValue: unknown }>;
  }
}

export const framedSheets = (): readonly { readonly id: string }[] => getSheetStack();

export const showSheet = (id: string, payload: unknown): Promise<unknown> =>
  SheetManager.show(id, { payload });

export const hideSheet = (id: string, answer: unknown): Promise<unknown> =>
  SheetManager.hide(id, { payload: answer });
