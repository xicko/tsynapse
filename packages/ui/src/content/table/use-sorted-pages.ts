import {
  createPaginatedRowModel,
  createSortedRowModel,
  rowPaginationFeature,
  rowSortingFeature,
  tableFeatures,
  useTable,
  type ColumnDef,
  type Row as TableRow,
  type RowData,
  type SortingState,
} from '@tanstack/react-table';
import { useMemo, useState } from 'react';

import { isBlank } from '../../components/name-parts';
import { inside } from '../shown-pages';

import type { Columns } from './columns';

const features = tableFeatures({
  rowSortingFeature,
  rowPaginationFeature,
  sortedRowModel: createSortedRowModel(),
  paginatedRowModel: createPaginatedRowModel(),
});

const words = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });

function inOrder<Row extends RowData>(
  one: TableRow<typeof features, Row>,
  other: TableRow<typeof features, Row>,
  column: string,
): number {
  const left = one.getValue(column);
  const right = other.getValue(column);
  if (typeof left === 'number' && typeof right === 'number') return left - right;
  return words.compare(String(left), String(right));
}

function toSort(value: string | number | undefined): string | number | undefined {
  if (typeof value === 'number') return Number.isNaN(value) ? undefined : value;
  return isBlank(value ?? '') ? undefined : value;
}

export type SortedBy = { readonly key: string; readonly descending?: boolean };

type Options<Row> = {
  readonly columns: Columns<Row>;
  readonly rows: readonly Row[];
  readonly keyOf: (row: Row) => string;
  readonly sortedBy: SortedBy | undefined;
  readonly pageSize: number | undefined;
};

export function useSortedPages<Row extends RowData>({
  columns,
  rows,
  keyOf,
  sortedBy,
  pageSize = Math.max(1, rows.length),
}: Options<Row>) {
  const [wanted, setPage] = useState(1);
  const [sorting, setSorting] = useState<SortingState>(
    sortedBy ? [{ id: sortedBy.key, desc: sortedBy.descending ?? false }] : [],
  );
  const pages = Math.ceil(rows.length / pageSize);
  const page = inside(wanted, pages);
  const definitions = useMemo(
    () =>
      columns.map(
        ({ key, value, numeric = false, sorts = true }): ColumnDef<typeof features, Row> => ({
          id: key,
          accessorFn: (row) => toSort(value(row)),
          enableSorting: sorts,
          sortDescFirst: numeric,
          sortFn: inOrder,
          sortUndefined: 'last',
        }),
      ),
    [columns],
  );
  const data = useMemo(() => [...rows], [rows]);
  const table = useTable({
    features,
    columns: definitions,
    data,
    getRowId: keyOf,
    enableMultiSort: false,
    autoResetPageIndex: false,
    state: { sorting, pagination: { pageIndex: page - 1, pageSize } },
    onSortingChange: (next) => {
      setSorting(next);
      setPage(1);
    },
  });
  const [sorted] = sorting;
  return {
    shown: table.getRowModel().rows.map(({ id, original }) => ({ id, row: original })),
    directionOf: (key: string) =>
      sorted?.id === key ? (sorted.desc ? 'descending' : 'ascending') : undefined,
    sortBy: (key: string) => table.getColumn(key)?.toggleSorting(),
    page,
    pages,
    setPage,
  } as const;
}
