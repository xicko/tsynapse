import { Text } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { codeStyle } from './monospace';
import { revealHidden } from './plain-text';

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
