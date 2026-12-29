import { t } from '@lingui/core/macro';
import { Ellipsis, ListChecks, X } from '@tamagui/lucide-icons';
import { IconButton, showMenu, type MenuItem, Text } from '@tsynapse/ui';
import { Toolbar } from '@tsynapse/ui/content/toolbar';

import { useSelectionKeys } from './selection-keys';
import type { Selection } from './use-selection';

const nothing = () => undefined;
const none: readonly MenuItem[] = [];

const allOf = ({ hasAll, chooseAll }: Selection): readonly MenuItem[] =>
  hasAll ? [] : [{ name: 'all', label: t`Select all`, icon: ListChecks, run: chooseAll }];

export function selectionMenu(
  selection: Selection,
  actions: readonly MenuItem[],
): readonly MenuItem[] {
  return [
    ...allOf(selection),
    { name: 'clear', label: t`Clear the selection`, icon: X, run: selection.clear },
    ...actions,
  ];
}

type SelectionBarProps = {
  readonly selection: Selection;
  readonly actions: readonly MenuItem[];
  readonly more?: readonly MenuItem[];
};

export function SelectionBar({ selection, actions, more = none }: SelectionBarProps) {
  const { count, hasAll, chooseAll, clear } = selection;
  useSelectionKeys({
    clear,
    chooseAll,
    remove: actions.find(({ danger }) => danger)?.run ?? nothing,
  });
  return (
    <Toolbar label={t`Selection`}>
      <IconButton label={t`Clear the selection`} icon={X} onPress={clear} />
      <Text role="status" flex={1} fontWeight="600" numberOfLines={1}>
        {t`${count} selected`}
      </Text>
      {more.length > 0 ? null : (
        <IconButton label={t`Select all`} icon={ListChecks} disabled={hasAll} onPress={chooseAll} />
      )}
      {actions.map(({ name, label, icon = Ellipsis, run }) => (
        <IconButton key={name} label={label} icon={icon} onPress={run} />
      ))}
      {more.length > 0 ? (
        <IconButton
          label={t`More`}
          icon={Ellipsis}
          aria-haspopup="menu"
          onPress={(pressed) => showMenu(t`Selection`, [...allOf(selection), ...more], pressed)}
        />
      ) : null}
    </Toolbar>
  );
}
