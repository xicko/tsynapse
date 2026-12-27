import { Suspense, use } from 'react';

import { SmoothHeight } from '../components/reveal';

import { InsteadOfRows } from './shown/instead';
import type { Column } from './table/columns';
import type { WholeTable, WholeTableProps } from './table/whole-table';

export type { Column };

let loading: Promise<{ readonly WholeTable: typeof WholeTable }> | undefined;

function loadTable() {
  loading ??= import('./table/whole-table');
  return loading;
}

function LoadedTable<Row extends object>(props: WholeTableProps<Row>) {
  const { WholeTable: Loaded } = use(loadTable());
  return <Loaded {...props} />;
}

export function DataTable<Row extends object>(props: WholeTableProps<Row>) {
  return (
    <SmoothHeight>
      <Suspense
        fallback={
          <InsteadOfRows busy problem={undefined} empty={props.empty} onRetry={undefined} />
        }
      >
        <LoadedTable {...props} />
      </Suspense>
    </SmoothHeight>
  );
}
