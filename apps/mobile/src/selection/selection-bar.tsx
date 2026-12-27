import { Ellipsis, ListChecks, X } from '@tamagui/lucide-icons';
import { IconButton, type MenuItem } from '@tsynapse/ui';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import { Text } from 'tamagui';

import { useSelectionKeys } from './selection-keys';
import type { Selection } from './use-selection';

const nothing = () => undefined;

export function selectionMenu(
  selection: Selection,
  actions: readonly MenuItem[],
): readonly MenuItem[] {
  return [
    ...(selection.hasAll
      ? []
      : [{ name: 'all', label: 'Select all', icon: ListChecks, run: selection.chooseAll }]),
    { name: 'clear', label: 'Clear the selection', icon: X, run: selection.clear },
    ...actions,
  ];
}

type SelectionBarProps = {
  readonly selection: Selection;
  readonly actions: readonly MenuItem[];
};

export function SelectionBar({ selection, actions }: SelectionBarProps) {
  const { ids, hasAll, chooseAll, clear } = selection;
  useSelectionKeys({
    clear,
    chooseAll,
    remove: actions.find(({ danger }) => danger)?.run ?? nothing,
  });
  return (
    <XStack role="toolbar" aria-label="Selection" items="center" gap="$1" minH="$true">
      <IconButton label="Clear the selection" icon={X} onPress={clear} />
      <Text role="status" flex={1} fontWeight="600" numberOfLines={1}>
        {`${ids.length} selected`}
      </Text>
      <IconButton label="Select all" icon={ListChecks} disabled={hasAll} onPress={chooseAll} />
      {actions.map(({ name, label, icon = Ellipsis, run }) => (
        <IconButton key={name} label={label} icon={icon} onPress={run} />
      ))}
    </Toolbar>
  );
}
