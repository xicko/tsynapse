import { BottomSheet, Section } from '@tsynapse/ui';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, XStack, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

import { hasPageKeys } from './page-keys';
import { shortcutLabel } from './use-shortcut';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'shortcuts-sheet': SheetDefinition;
  }
}

type Keys = { readonly action: string; readonly keys: string | undefined };

function groupsHere(): readonly { readonly title: string; readonly keys: readonly Keys[] }[] {
  const inApp = hasPageKeys();
  const onApple = shortcutLabel('k') === '⌘K';
  return [
    {
      title: 'Everywhere',
      keys: [
        { action: 'Search and commands', keys: shortcutLabel('k') },
        { action: 'Show or hide the names in the sidebar', keys: shortcutLabel('b') },
        ...(inApp
          ? [
              {
                action: 'Open the pages in the order of the sidebar',
                keys: `${shortcutLabel('1')} to 9`,
              },
              { action: 'Settings', keys: shortcutLabel(',') },
            ]
          : []),
        { action: 'This list', keys: '?' },
      ],
    },
    {
      title: 'In a list',
      keys: [
        { action: 'Search in it', keys: inApp ? `/ or ${shortcutLabel('f')}` : '/' },
        { action: 'Show the next or the previous one beside it', keys: '↑ ↓' },
        { action: 'Go into what is shown, and back', keys: 'Enter, Esc' },
        { action: 'Delete the chosen one', keys: onApple ? '⌫' : 'Delete' },
        {
          action: 'Select several files or notifications',
          keys: onApple ? '⌘ or ⇧ and a click' : 'Ctrl or Shift and a click',
        },
        { action: 'Open the menu of a row', keys: 'Shift+F10 or a right click' },
      ],
    },
    {
      title: 'In a text',
      keys: [{ action: 'Send a note or a message to an agent', keys: shortcutLabel('↵') }],
    },
  ];
}

export function ShortcutsSheet() {
  return (
    <BottomSheet id="shortcuts-sheet" title="Keyboard shortcuts">
      <SheetScroll>
        <YStack gap="$5">
          {groupsHere().map(({ title, keys: rows }) => (
            <Section key={title} label={title}>
              {rows.map(({ action, keys }) => (
                <XStack key={action} justify="space-between" gap="$4">
                  <Text shrink={1}>{action}</Text>
                  <Text color="$textMuted" shrink={0}>
                    {keys}
                  </Text>
                </XStack>
              ))}
            </Section>
          ))}
        </YStack>
      </SheetScroll>
    </BottomSheet>
  );
}
