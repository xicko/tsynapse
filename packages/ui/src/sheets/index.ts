import type { ConfirmRequest } from '../components/confirm-sheet';
import type { OfferedItems } from '../menu/menu-sheet';

export {
  FlatList,
  getSheetStack,
  ScrollView,
  SheetManager,
  SheetProvider,
  SheetRegister,
} from 'react-native-actions-sheet';

type Carried = { readonly payload?: unknown; readonly returnValue?: unknown };
type Nothing = { readonly payload?: undefined; readonly returnValue?: undefined };

export type SheetDefinition<Carries extends Carried = Nothing> = Carries;

export interface Sheets {
  'confirm-sheet': SheetDefinition<{
    payload: ConfirmRequest;
    returnValue: ConfirmRequest | undefined;
  }>;
  'menu-sheet': SheetDefinition<{ payload: OfferedItems }>;
}

export type SheetProps<Id extends keyof Sheets> = {
  readonly sheetId: string;
  readonly payload?: Sheets[Id] extends { readonly payload: infer Payload } ? Payload : undefined;
};

type NamedSheets = Sheets;

declare module 'react-native-actions-sheet' {
  interface Sheets extends NamedSheets {}
}
