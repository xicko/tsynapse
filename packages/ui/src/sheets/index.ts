import type { ConfirmRequest } from '../components/confirm';
import type { OfferedItems } from '../menu/menu-sheet';
import { bringSheet, framedSheets, hideSheet, showSheet } from './shown-sheets';

export { AboveContent } from './above-content';
export { lateSheet } from './late-sheet';
export { SheetFooter } from './sheet-footer';
export { SheetHost } from './sheet-host';
export { SheetList } from './sheet-list';
export { ToastsAboveSheets } from './toasts-above-sheets';
export { useShowFirstWrong } from './wrong-fields';

type Carried = { readonly payload?: unknown; readonly returnValue?: unknown };
type Nothing = { readonly payload: undefined; readonly returnValue: undefined };

export type SheetDefinition<Carries extends Carried = Nothing> = Carries &
  Omit<Nothing, keyof Carries>;

export interface Sheets {
  'confirm-sheet': SheetDefinition<{
    payload: ConfirmRequest;
    returnValue: ConfirmRequest | undefined;
  }>;
  'menu-sheet': SheetDefinition<{ payload: OfferedItems }>;
}

type SheetId = keyof Sheets;
export type SheetProps<Id extends SheetId> = {
  readonly sheetId: string;
  readonly payload?: Sheets[Id]['payload'];
};

export const SheetManager = {
  bring: (id: SheetId) => bringSheet(id),

  show: <Id extends SheetId>(id: Id, options: { readonly payload?: Sheets[Id]['payload'] } = {}) =>
    showSheet(id, options.payload) as Promise<Sheets[Id]['returnValue'] | undefined>,

  hide: <Id extends SheetId>(
    id: Id | (string & {}),
    options: { readonly payload?: Sheets[Id]['returnValue'] | undefined } = {},
  ) => hideSheet(id, options.payload),
};

export const getSheetStack = framedSheets;
