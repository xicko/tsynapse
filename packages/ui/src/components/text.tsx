import type { ComponentProps } from 'react';
import { Platform } from 'react-native';
import { Text as TextPart } from 'tamagui';

export { TextPart };
export type TextProps = ComponentProps<typeof TextPart>;

type Line = Pick<TextProps, 'lineHeight'>;

const lineOf = (fontSize: TextProps['fontSize']): Line =>
  typeof fontSize === 'string' ? { lineHeight: fontSize as TextProps['lineHeight'] } : {};

const belowTheTitleOfThePage = Platform.OS === 'web' ? { 'aria-level': 2 } : {};

export function Text({ fontSize = '$3', role, ...rest }: TextProps) {
  return (
    <TextPart
      fontSize={fontSize}
      {...lineOf(fontSize)}
      {...(role ? { role } : {})}
      {...(role === 'heading' ? belowTheTitleOfThePage : {})}
      {...rest}
    />
  );
}
