import type { GestureResponderEvent } from 'react-native';

import { placeOf } from './menu-trigger.web';
import { openMenu, type MenuItem } from './open-menu';

export function showMenu(
  _title: string,
  items: readonly MenuItem[],
  event: GestureResponderEvent,
): void {
  const click = event as unknown as MouseEvent;
  const row = click.currentTarget as HTMLElement;
  openMenu({ items, ...placeOf(click, row), leave: () => row.focus({ preventScroll: true }) });
}
