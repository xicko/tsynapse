import type { ConfirmRequest } from '../components/confirm-sheet';
import type { OfferedItems } from '../menu/menu-sheet';
import { framedSheets, hideSheet, showSheet } from './shown-sheets';

export { FlatList, ScrollView } from './lists';
export { SheetHost } from './sheet-host';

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
type PayloadOf<Id extends SheetId> = Sheets[Id] extends { readonly payload: infer Payload }
  ? Payload
  : undefined;
type AnswerOf<Id extends SheetId> = Sheets[Id] extends { readonly returnValue: infer Answer }
  ? Answer
  : undefined;

export type SheetProps<Id extends SheetId> = {
  readonly sheetId: string;
  readonly payload?: PayloadOf<Id>;
};

export const SheetManager = {
  show: <Id extends SheetId>(id: Id, options: { readonly payload?: PayloadOf<Id> } = {}) =>
    showSheet(id, options.payload) as Promise<AnswerOf<Id> | undefined>,

  hide: <Id extends SheetId>(
    id: Id | (string & {}),
    options: { readonly payload?: AnswerOf<Id> | undefined } = {},
  ) => hideSheet(id, options.payload),
};

export const getSheetStack = framedSheets;
