import { SheetManager } from '../sheets';
import type { MenuItem, MenuPlace } from './open-menu';

export function showMenu(
  title: string,
  items: readonly MenuItem[],
  _pressed: object,
  _place?: MenuPlace,
): void {
  void SheetManager.show('menu-sheet', { payload: { title, items } });
}
