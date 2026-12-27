import type { ComponentProps } from 'react';
import { Platform } from 'react-native';
import { Text as TextPart } from 'tamagui';

import { useLiveRegion, type Telling } from './live-region';

export { TextPart };
export type TextProps = ComponentProps<typeof TextPart>;

type Line = Pick<TextProps, 'lineHeight'>;

const lineOf = (fontSize: TextProps['fontSize']): Line =>
  typeof fontSize === 'string' ? { lineHeight: fontSize as TextProps['lineHeight'] } : {};

function tellingOf({ role, 'aria-live': live }: TextProps): Telling | undefined {
  if (live) return live === 'off' ? undefined : live;
  if (role === 'alert') return 'assertive';
  return role === 'status' ? 'polite' : undefined;
}

function SpokenText({ telling, ...rest }: TextProps & { readonly telling: Telling }) {
  return <TextPart {...rest} {...useLiveRegion(telling)} />;
}

export function Text({ fontSize = '$3', ...rest }: TextProps) {
  const text = { fontSize, ...lineOf(fontSize), ...rest };
  const telling = tellingOf(rest);
  return telling ? <SpokenText telling={telling} {...text} /> : <TextPart {...text} />;
}
