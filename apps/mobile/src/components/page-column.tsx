import { oneOff, scale } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { YStack } from 'tamagui';

export const pageEdge = scale.space[4];
export const spaceBelow = oneOff(120, 'the end of a list stays clear of the thumb');

export const columnWidths = { list: 900, text: 760, controls: 560 } as const;

export type ColumnKind = keyof typeof columnWidths;

export function columnStyle(kind: ColumnKind) {
  return {
    width: '100%',
    maxWidth: columnWidths[kind],
    alignSelf: 'center',
    paddingHorizontal: pageEdge,
  } as const;
}

type PageColumnProps = ComponentProps<typeof YStack> & { readonly kind: ColumnKind };

export function PageColumn({ kind, ...props }: PageColumnProps) {
  return <YStack width="100%" maxW={columnWidths[kind]} self="center" px={pageEdge} {...props} />;
}
