import type { ComponentProps } from 'react';
import { Platform } from 'react-native';
import { Text as TextPart } from 'tamagui';

import { linesForLetters } from '../theme/letters';

import { useLiveRegion, type Telling } from './live-region';

export { TextPart };
export type TextProps = ComponentProps<typeof TextPart>;

type Line = Pick<TextProps, 'lineHeight'>;

const lineOf = (fontSize: TextProps['fontSize']): Line =>
  typeof fontSize === 'string' ? { lineHeight: fontSize as TextProps['lineHeight'] } : {};

const belowTheTitleOfThePage = Platform.OS === 'web' ? { 'aria-level': 2 } : {};

type Heard = Exclude<Telling, 'off'>;

function tellingOf({ role, 'aria-live': live }: TextProps): Heard | undefined {
  if (live) return live === 'off' ? undefined : live;
  if (role === 'alert') return 'assertive';
  return role === 'status' ? 'polite' : undefined;
}

function SpokenText({ telling, ...rest }: TextProps & { readonly telling: Heard }) {
  const isNews = rest.role === 'status' || rest.role === 'alert';
  return <TextPart {...rest} {...useLiveRegion(telling, !isNews)} />;
}

const linesOf = (lines: TextProps['numberOfLines']) =>
  typeof lines === 'number' ? { numberOfLines: linesForLetters(lines) } : {};

export function Text({ fontSize = '$3', ...rest }: TextProps) {
  const text = {
    fontSize,
    ...lineOf(fontSize),
    ...(rest.role === 'heading' ? belowTheTitleOfThePage : {}),
    ...rest,
    ...linesOf(rest.numberOfLines),
  };
  const telling = tellingOf(rest);
  return telling ? <SpokenText telling={telling} {...text} /> : <TextPart {...text} />;
}
