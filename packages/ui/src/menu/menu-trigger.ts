import type { AccessibilityActionEvent } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';

import type { MenuItem } from './open-menu';

export function menuTrigger(title: string, items: readonly MenuItem[]): object {
  if (items.length === 0) return {};
  const possible = items.filter(({ blocked }) => blocked === undefined);
  return {
    accessibilityActions: possible.map(({ name, label }) => ({ name, label })),
    onAccessibilityAction: ({ nativeEvent }: AccessibilityActionEvent) =>
      possible.find(({ name }) => name === nativeEvent.actionName)?.run(),
    onLongPress: () => void SheetManager.show('menu-sheet', { payload: { title, items } }),
  };
}
