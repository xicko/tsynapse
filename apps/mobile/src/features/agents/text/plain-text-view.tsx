import type { ComponentProps } from 'react';
import { Platform } from 'react-native';
import { Text } from 'tamagui';

import { revealHidden } from './plain-text';

const monospace = Platform.select({
  ios: 'Menlo',
  android: 'monospace',
  default: 'ui-monospace, Menlo, Consolas, "DejaVu Sans Mono", monospace',
});

const codeStyle = { fontFamily: monospace, writingDirection: 'ltr' } as const;

type PlainTextProps = Omit<ComponentProps<typeof Text>, 'children' | 'style'> & {
  readonly children: string;
  readonly code?: boolean;
};

export function PlainText({ children, code = false, ...props }: PlainTextProps) {
  return (
    <Text select="text" {...(code ? { style: codeStyle } : {})} {...props}>
      {revealHidden(children)}
    </Text>
  );
}
