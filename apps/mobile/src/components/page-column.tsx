import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

export const pageEdge = 16;
export const spaceBelow = 120;

const widths = { list: 900, text: 760, controls: 560 } as const;

export type ColumnKind = keyof typeof widths;

export function columnStyle(kind: ColumnKind) {
  return {
    width: '100%',
    maxWidth: widths[kind],
    alignSelf: 'center',
    paddingHorizontal: pageEdge,
  } as const;
}

type PageColumnProps = ComponentProps<typeof YStack> & { readonly kind: ColumnKind };

export function PageColumn({ kind, ...props }: PageColumnProps) {
  return <YStack width="100%" maxW={widths[kind]} self="center" px={pageEdge} {...props} />;
}
