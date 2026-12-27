import { t } from '@lingui/core/macro';
import { useMemo } from 'react';

import { DataTable, type Column } from '../data-table';

import type { Line, Moment } from './points';

type ValuesTableProps = {
  readonly label: string;
  readonly lines: readonly Line[];
  readonly moments: readonly Moment[];
  readonly format: (value: number) => string;
  readonly whenOf: (at: number) => string;
};

const newestFirst = { key: 'time', descending: true } as const;
const keyOf = ({ at }: Moment) => String(at);

export function ValuesTable({ label, lines, moments, format, whenOf }: ValuesTableProps) {
  const columns = useMemo(
    (): readonly Column<Moment>[] => [
      { key: 'time', title: t`Time`, value: ({ at }) => at, text: ({ at }) => whenOf(at) },
      ...lines.map(({ name }, index) => ({
        key: `line-${index}`,
        title: name,
        numeric: true,
        value: ({ values }: Moment) => values[index],
        text: ({ values }: Moment) => {
          const value = values[index];
          return value === undefined ? '' : format(value);
        },
      })),
    ],
    [lines, format, whenOf],
  );
  return (
    <DataTable
      label={label}
      columns={columns}
      rows={moments}
      keyOf={keyOf}
      sortedBy={newestFirst}
      pageSize={8}
      empty={t`No values`}
    />
  );
}
