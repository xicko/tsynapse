import { SheetManager } from 'react-native-actions-sheet';

import type { MenuItem } from './open-menu';

export function showMenu(title: string, items: readonly MenuItem[], _pressed: object): void {
  void SheetManager.show('menu-sheet', { payload: { title, items } });
}
