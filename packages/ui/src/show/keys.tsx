import { t } from '@lingui/core/macro';
import { Fragment } from 'react';
import { View, XStack } from 'tamagui';

import { Text } from '../components/text';

const spoken: Readonly<Record<string, string>> = {
  '⌘': 'Command',
  '⌥': 'Option',
  '⇧': 'Shift',
  '⌃': 'Control',
  '⌫': 'Backspace',
  '↵': 'Enter',
  '↑': t`Up`,
  '↓': t`Down`,
  '←': t`Left`,
  '→': t`Right`,
  '/': t`Slash`,
  ',': t`Comma`,
  '?': t`Question mark`,
  Ctrl: 'Control',
  Esc: 'Escape',
  '1–9': t`1 to 9`,
};

const or = t`or`;

type Together = readonly string[];

function KeyCap({ children }: { readonly children: string }) {
  return (
    <View
      minW="$5"
      items="center"
      px="$1.5"
      py="$0.5"
      rounded="$2"
      borderWidth="$line.hairline"
      borderBottomWidth="$line.strong"
      borderColor="$borderStrong"
      bg="$control"
    >
      <Text fontSize="$1" fontWeight="500" color="$color">
        {children}
      </Text>
    </View>
  );
}

type KeysProps = { readonly ways: readonly Together[]; readonly then?: string };

export function Keys({ ways, then }: KeysProps) {
  const said = ways.map((keys) => keys.map((key) => spoken[key] ?? key).join(' ')).join(` ${or} `);
  const label = [said, then].filter(Boolean).join(' ');
  return (
    <XStack
      role="img"
      aria-label={label}
      shrink={0}
      maxW="100%"
      items="center"
      flexWrap="wrap"
      gap="$1"
      style={{ direction: 'ltr' }}
    >
      {ways.map((keys, way) => (
        <Fragment key={keys.join('+')}>
          {way > 0 ? (
            <Text px="$1" fontSize="$1" color="$textMuted">
              {or}
            </Text>
          ) : null}
          {keys.map((key) => (
            <KeyCap key={key}>{key}</KeyCap>
          ))}
        </Fragment>
      ))}
      {then ? (
        <Text paddingInlineStart="$1" fontSize="$1" color="$textMuted">
          {then}
        </Text>
      ) : null}
    </XStack>
  );
}
