import { ListChecks, X } from '@tamagui/lucide-icons';
import { Button, type MenuItem } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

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
    <XStack role="toolbar" aria-label="Selection" items="center" gap="$1" minH={44}>
      <Button
        look="ghost"
        width={44}
        height={44}
        p={0}
        aria-label="Clear the selection"
        icon={<X size={20} />}
        onPress={clear}
      />
      <Text role="status" flex={1} fontWeight="600" numberOfLines={1}>
        {`${ids.length} selected`}
      </Text>
      <Button
        look="ghost"
        width={44}
        height={44}
        p={0}
        aria-label="Select all"
        icon={<ListChecks size={20} />}
        disabled={hasAll}
        onPress={chooseAll}
      />
      {actions.map(({ name, label, icon: Icon, danger, run }) => (
        <Button
          key={name}
          look={danger ? 'dangerGhost' : 'ghost'}
          width={44}
          height={44}
          p={0}
          aria-label={label}
          icon={Icon ? <Icon size={20} /> : undefined}
          onPress={run}
        />
      ))}
    </XStack>
  );
}
