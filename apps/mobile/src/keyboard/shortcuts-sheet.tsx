import { BottomSheet, Section, Text } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { Keys } from '@tsynapse/ui/show/keys';
import { XStack, YStack } from 'tamagui';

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
  const holding = onApple ? '⌘' : 'Ctrl';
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
              { action: 'New terminal', ways: held('t') },
              {
                action: 'Make everything bigger, smaller or normal',
                ways: [
                  [holding, '+'],
                  [holding, '-'],
                  [holding, '0'],
                ],
              },
              ...(onApple ? [{ action: 'Go to the page before', ways: held('[') }] : []),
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
    ...(inApp
      ? [
          {
            title: 'In the terminals',
            actions: [
              {
                action: 'Show the next or the previous tab',
                ways: onApple
                  ? [
                      ['⌘', '⇧', ']'],
                      ['⌘', '⇧', '['],
                    ]
                  : [
                      ['Ctrl', 'Tab'],
                      ['Ctrl', 'Shift', 'Tab'],
                    ],
              },
              {
                action: 'Close the tab. Its terminal runs on',
                ways: onApple ? [['⌘', 'W']] : [['Ctrl', 'Shift', 'W']],
              },
            ],
          },
        ]
      : []),
    {
      title: 'Two agents side by side',
      actions: [
        {
          action: 'Open one beside the other',
          ways: [[onApple ? '⌘' : 'Ctrl']],
          then: 'and a click',
        },
        { action: 'Go to the one beside', ways: onApple ? [['⌘', '⌥', '→']] : [['Alt', '→']] },
      ],
    },
    {
      title: 'In a text',
      actions: [
        { action: 'Send a message', ways: held('↵') },
        {
          action: 'Take the message that is suggested',
          ways: [['Tab']],
          then: 'in an empty field',
        },
      ],
    },
  ];
}

export function ShortcutsSheet() {
  return (
    <BottomSheet id="shortcuts-sheet" title="Keyboard shortcuts">
      <YStack gap="$5">
        {groupsHere().map(({ title, actions }) => (
          <Section key={title} label={title}>
            {actions.map(({ action, ...keys }) => (
              <XStack key={action} items="center" flexWrap="wrap" columnGap="$4" rowGap="$1">
                <Text grow={1} shrink={1} flexBasis="50%">
                  {action}
                </Text>
                <Keys {...keys} />
              </XStack>
            ))}
          </Section>
        ))}
      </YStack>
    </BottomSheet>
  );
}
