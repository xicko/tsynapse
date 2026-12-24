import type { GestureResponderEvent } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';

import type { MenuItem } from './open-menu';

export function showMenu(
  title: string,
  items: readonly MenuItem[],
  _event: GestureResponderEvent,
): void {
  void SheetManager.show('menu-sheet', { payload: { title, items } });
}
