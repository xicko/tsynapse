import { BottomSheet, Section } from '@tsynapse/ui';
import { Keys } from '@tsynapse/ui/show/keys';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

import { hasPageKeys } from './page-keys';
import { shortcutLabel } from './use-shortcut';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'shortcuts-sheet': SheetDefinition;
  }
}

type Ways = readonly (readonly string[])[];
type Action = { readonly action: string; readonly ways: Ways; readonly then?: string };

const held = (letter: string): Ways => {
  const label = shortcutLabel(letter) ?? '';
  return [label.startsWith('⌘') ? ['⌘', label.slice(1)] : label.split('+')];
};

function groupsHere(): readonly { readonly title: string; readonly actions: readonly Action[] }[] {
  const inApp = hasPageKeys();
  const onApple = shortcutLabel('k') === '⌘K';
  return [
    {
      title: 'Everywhere',
      actions: [
        { action: 'Search and commands', ways: held('k') },
        { action: 'Show or hide the names in the sidebar', ways: held('b') },
        ...(inApp
          ? [
              { action: 'Open the pages in the order of the sidebar', ways: held('1–9') },
              { action: 'Settings', ways: held(',') },
            ]
          : []),
        { action: 'This list', ways: [['?']] },
      ],
    },
    {
      title: 'In a list',
      actions: [
        { action: 'Search in it', ways: [['/'], ...(inApp ? held('f') : [])] },
        { action: 'Show the next or the previous one beside it', ways: [['↑'], ['↓']] },
        { action: 'Go into what is shown', ways: [['Enter']] },
        { action: 'Go back', ways: [['Esc']] },
        { action: 'Delete the chosen one', ways: [[onApple ? '⌫' : 'Delete']] },
        {
          action: 'Select several files or notifications',
          ways: onApple ? [['⌘'], ['⇧']] : [['Ctrl'], ['Shift']],
          then: 'and a click',
        },
        { action: 'Open the menu of a row', ways: [['Shift', 'F10']], then: 'or a right click' },
      ],
    },
    {
      title: 'In a text',
      actions: [{ action: 'Send a note or a message to an agent', ways: held('↵') }],
    },
  ];
}

export function ShortcutsSheet() {
  return (
    <BottomSheet id="shortcuts-sheet" title="Keyboard shortcuts">
      <SheetScroll>
        <YStack gap="$5">
          {groupsHere().map(({ title, actions }) => (
            <Section key={title} label={title}>
              {actions.map(({ action, ...keys }) => (
                <XStack key={action} items="center" justify="space-between" gap="$4">
                  <Text flex={1} minW={0}>
                    {action}
                  </Text>
                  <Keys {...keys} />
                </XStack>
              ))}
            </Section>
          ))}
        </YStack>
      </SheetScroll>
    </BottomSheet>
  );
}
