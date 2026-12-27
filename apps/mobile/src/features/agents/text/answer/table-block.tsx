import { scale } from '@tsynapse/ui';
import { memo } from 'react';
import { ScrollView } from 'react-native';
import { XStack, YStack } from 'tamagui';

import type { Table } from '../markdown/blocks';

import { columnWidths } from './column-widths';
import { InlineText } from './inline-text';

const besideText = scale.space[3];
const inside = { flexGrow: 1 } as const;

type CellsProps = {
  readonly cells: readonly string[];
  readonly widths: readonly number[];
  readonly alignments: Table['alignments'];
  readonly isHeader?: boolean;
};

function sameCells(before: CellsProps, after: CellsProps): boolean {
  return (
    before.cells.join('|') === after.cells.join('|') &&
    before.widths.join() === after.widths.join() &&
    before.alignments.join() === after.alignments.join()
  );
}

const Cells = memo(function Cells({ cells, widths, alignments, isHeader = false }: CellsProps) {
  return (
    <XStack
      role="row"
      borderTopWidth={isHeader ? 0 : '$line.hairline'}
      borderColor="$borderColor"
      bg={isHeader ? '$field' : 'transparent'}
    >
      {cells.map((cell, column) => (
        <YStack
          key={column}
          role={isHeader ? 'columnheader' : 'cell'}
          grow={1}
          shrink={0}
          width={(widths[column] ?? 0) + 2 * besideText}
          px={besideText}
          py="$2"
        >
          <InlineText
            size="small"
            weight={isHeader ? '600' : '400'}
            align={alignments[column] ?? 'left'}
          >
            {cell}
          </InlineText>
        </YStack>
      ))}
    </XStack>
  );
}, sameCells);

export function TableBlock({ table }: { readonly table: Table }) {
  const { header, alignments, rows } = table;
  const widths = columnWidths(table);
  return (
    <YStack rounded="$4" borderWidth="$line.hairline" borderColor="$borderColor" overflow="hidden">
      <ScrollView horizontal contentContainerStyle={inside}>
        <YStack role="table" grow={1} bg="$surface">
          <Cells isHeader cells={header} widths={widths} alignments={alignments} />
          {rows.map(({ cells }, index) => (
            <Cells key={index} cells={cells} widths={widths} alignments={alignments} />
          ))}
        </YStack>
      </ScrollView>
    </YStack>
  );
}
