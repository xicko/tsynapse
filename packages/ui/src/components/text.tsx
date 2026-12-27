import type { ComponentProps } from 'react';
import { Text as TextPart } from 'tamagui';

export { TextPart };
export type TextProps = ComponentProps<typeof TextPart>;

type Line = Pick<TextProps, 'lineHeight'>;

const lineOf = (fontSize: TextProps['fontSize']): Line =>
  typeof fontSize === 'string' ? { lineHeight: fontSize as TextProps['lineHeight'] } : {};

export function Text({ fontSize = '$3', ...rest }: TextProps) {
  return <TextPart fontSize={fontSize} {...lineOf(fontSize)} {...rest} />;
}
