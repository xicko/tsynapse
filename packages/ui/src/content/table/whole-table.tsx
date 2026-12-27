import { t } from '@lingui/core/macro';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import { Reveal, SmoothHeight } from '../../components/reveal';
import { faded } from '../../theme/faded';
import { Pagination } from '../pagination';
import { InsteadOfRows, ProblemWithRetry } from '../shown/instead';

import { widthOf, type Column } from './columns';
import { HeaderRow } from './header-row';
import { Sideways } from './sideways';
import { TableRow } from './table-row';
import { useSortedPages, type SortedBy } from './use-sorted-pages';

export type WholeTableProps<Row> = {
  readonly label: string;
  readonly columns: readonly Column<Row>[];
  readonly rows: readonly Row[];
  readonly keyOf: (row: Row) => string;
  readonly empty: string;
  readonly sortedBy?: SortedBy;
  readonly pageSize?: number;
  readonly busy?: boolean;
  readonly problem?: string | undefined;
  readonly onRetry?: () => void;
  readonly onPress?: (row: Row) => void;
  readonly canPress?: (row: Row) => boolean;
};

export function WholeTable<Row extends object>({
  label,
  columns,
  rows,
  keyOf,
  empty,
  sortedBy,
  pageSize,
  busy = false,
  problem,
  onRetry,
  onPress,
  canPress,
}: WholeTableProps<Row>) {
  const { shown, directionOf, sortBy, page, pages, setPage } = useSortedPages({
    columns,
    rows,
    keyOf,
    sortedBy,
    pageSize,
  });
  const needs = columns.reduce((sum, column) => sum + widthOf(column), 0);
  const first = (page - 1) * (pageSize ?? 0) + 2;
  const isEmpty = rows.length === 0;
  return (
    <YStack gap="$3" width="100%">
      <YStack
        bg="$surface"
        borderWidth="$line.hairline"
        borderColor="$borderColor"
        rounded="$4"
        overflow="hidden"
      >
        <Reveal open={!isEmpty && Boolean(problem)}>
          <ProblemWithRetry problem={problem} onRetry={onRetry} />
        </Reveal>
        <SmoothHeight>
          <Sideways label={label} needs={needs}>
            <YStack
              role="table"
              grow={1}
              aria-label={label}
              aria-busy={busy}
              {...{ 'aria-rowcount': rows.length + 1 }}
            >
              <HeaderRow columns={columns} directionOf={directionOf} sortBy={sortBy} />
              <YStack
                role="rowgroup"
                animation="quick"
                animateOnly={['opacity']}
                opacity={busy ? faded.waiting : 1}
              >
                {shown.map(({ id, row }, index) => (
                  <TableRow
                    key={id}
                    columns={columns}
                    row={row}
                    place={first + index}
                    onPress={!canPress || canPress(row) ? onPress : undefined}
                  />
                ))}
              </YStack>
            </YStack>
          </Sideways>
          {isEmpty ? (
            <InsteadOfRows busy={busy} problem={problem} empty={empty} onRetry={onRetry} />
          ) : null}
        </SmoothHeight>
      </YStack>
      <Pagination label={t`Pages of ${label}`} page={page} pages={pages} onChange={setPage} />
    </YStack>
  );
}

export type WithTableProps = {
  readonly empty: string;
  readonly children: (Table: typeof WholeTable) => ReactNode;
};

export function WithTable({ children }: WithTableProps) {
  return children(WholeTable);
}
