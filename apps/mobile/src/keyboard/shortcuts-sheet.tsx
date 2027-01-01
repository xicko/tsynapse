import { t } from '@lingui/core/macro';
import { BottomSheet, Group, Section, SwitchRow, Text } from '@tsynapse/ui';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { Keys } from '@tsynapse/ui/show/keys';
import { XStack, YStack } from 'tamagui';

import { newLineInText, newLineWhereEnterSends } from './new-line-keys';
import { useOneKeyStore } from './one-key-store';
import { hasPageKeys, pageLetters } from './page-keys';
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

const orOff = (ways: Ways): Omit<Action, 'action'> =>
  ways.length > 0 ? { ways } : { ways, then: t`Off` };

type ActionGroup = { readonly title: string; readonly actions: readonly Action[] };

function groupsHere(withOneKey: boolean): readonly ActionGroup[] {
  const inApp = hasPageKeys();
  const onApple = shortcutLabel('k') === '⌘K';
  const holding = onApple ? '⌘' : 'Ctrl';
  const alone = (...keys: readonly string[]): Ways => (withOneKey ? [keys] : []);
  return [
    {
      title: t`Everywhere`,
      actions: [
        { action: t`Search and commands`, ways: held('k') },
        { action: t`Show or hide the names in the sidebar`, ways: held('b') },
        {
          action: t`Add something new on this page`,
          ...orOff(inApp ? held('n') : alone('N')),
        },
        ...(inApp
          ? [
              { action: t`Open the pages in the order of the sidebar`, ways: held('1–9') },
              { action: t`Settings`, ways: held(',') },
              { action: t`New terminal`, ways: held('t') },
              {
                action: t`Make everything bigger, smaller or normal`,
                ways: [
                  [holding, '+'],
                  [holding, '-'],
                  [holding, '0'],
                ],
              },
              {
                action: t`Go to the page before or after it`,
                ways: onApple
                  ? [...held('['), ...held(']')]
                  : [
                      ['Alt', '←'],
                      ['Alt', '→'],
                    ],
              },
            ]
          : []),
        { action: t`This list`, ways: [...alone('?'), ...held('/')] },
      ],
    },
    ...(inApp
      ? []
      : [
          {
            title: t`Open a page: one key, then the other`,
            actions: pageLetters().map(({ title, letter }) => ({
              action: title,
              ...orOff(alone('G', letter.toUpperCase())),
            })),
          },
        ]),
    {
      title: t`In a list`,
      actions: [
        { action: t`Search in it`, ...orOff([...alone('/'), ...(inApp ? held('f') : [])]) },
        {
          action: t`Show the next or the previous one beside it`,
          ways: [['↓'], ['↑'], ...alone('J'), ...alone('K')],
        },
        { action: t`Go into what is shown`, ways: [['Enter']] },
        { action: t`Go back`, ways: [['Esc']] },
        { action: t`Delete the chosen one`, ways: [[onApple ? '⌫' : 'Delete']] },
        {
          action: t`Select several files or notifications`,
          ways: onApple ? [['⌘'], ['⇧']] : [['Ctrl'], ['Shift']],
          then: t`and a click`,
        },
        { action: t`Select all`, ways: held('a'), then: t`after the first one` },
        { action: t`Open the menu of a row`, ways: [['Shift', 'F10']], then: t`or a right click` },
      ],
    },
    {
      title: t`In the terminals`,
      actions: [
        ...(inApp
          ? [
              {
                action: t`Show the next or the previous tab`,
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
                action: t`Close the tab. Its terminal runs on`,
                ways: onApple ? [['⌘', 'W']] : [['Ctrl', 'Shift', 'W']],
              },
            ]
          : []),
        {
          action: t`Divide to the right`,
          ways: onApple ? [['⌘', 'D']] : [['Ctrl', 'Shift', 'D']],
        },
        {
          action: t`Divide downwards`,
          ways: onApple ? [['⌘', 'E']] : [['Ctrl', 'Shift', 'E']],
        },
        { action: t`Go to the one beside`, ways: onApple ? [['⌘', '⌥', '→']] : [['Alt', '→']] },
      ],
    },
    {
      title: t`Two agents side by side`,
      actions: [
        {
          action: t`Open one beside the other`,
          ways: [[onApple ? '⌘' : 'Ctrl']],
          then: t`and a click`,
        },
        { action: t`Go to the one beside`, ways: onApple ? [['⌘', '⌥', '→']] : [['Alt', '→']] },
      ],
    },
    {
      title: t`In a session of an agent`,
      actions: [
        { action: t`Send the message`, ways: [[onApple ? '↵' : 'Enter']] },
        {
          action: t`Send it after this turn`,
          ways: [onApple ? ['⌥', '↵'] : ['Alt', 'Enter']],
        },
        { action: t`Begin a new line`, ...newLineWhereEnterSends() },
        { action: t`Stop this turn`, ways: [['Esc']] },
        { action: t`Show only the answers, the steps or everything`, ways: held('o') },
      ],
    },
    {
      title: t`In a text`,
      actions: [
        { action: t`Begin a new line`, ...newLineInText() },
        { action: t`Send a message`, ways: held('↵') },
        {
          action: t`Take the message that is suggested`,
          ways: [['Tab']],
          then: t`in an empty field`,
        },
      ],
    },
  ];
}

export function ShortcutsSheet() {
  const isOn = useOneKeyStore((state) => state.isOn);
  const setOn = useOneKeyStore((state) => state.setOn);
  return (
    <BottomSheet id="shortcuts-sheet" title={t`Keyboard shortcuts`}>
      <YStack gap="$5">
        {groupsHere(isOn).map(({ title, actions }) => (
          <Section key={title} label={title}>
            {actions.map(({ action, ...keys }) => (
              <XStack key={action} items="center" flexWrap="wrap" columnGap="$4" rowGap="$1">
                <Text grow={1} shrink={0} flexBasis="50%" maxW="100%">
                  {action}
                </Text>
                <Keys {...keys} />
              </XStack>
            ))}
          </Section>
        ))}
        <Group>
          <SwitchRow
            label={t`Shortcuts with a single key`}
            icon="keys"
            hint={t`Turn it off when you use voice control.`}
            value={isOn}
            onChange={setOn}
          />
        </Group>
      </YStack>
    </BottomSheet>
  );
}
