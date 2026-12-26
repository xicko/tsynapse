import { showToast } from '@tsynapse/ui';
import { DataTable, type Column } from '@tsynapse/ui/content/data-table';
import { Pagination } from '@tsynapse/ui/content/pagination';
import { useState } from 'react';
import { YStack } from 'tamagui';

import type { MockItem } from '../mock-data';
import { nothingHappens, type Family, type ShownProps } from '../specimen';

const sizeOf = ({ key }: MockItem) => ((Number(key) * 7 + 3) % 11) * 1_234;
const nameOf = ({ title }: MockItem) => title;
const keyOf = ({ key }: MockItem) => key;

const columns: readonly Column<MockItem>[] = [
  { key: 'name', title: 'Name', value: nameOf, width: 200 },
  { key: 'about', title: 'About', value: ({ detail }) => detail, sorts: false, width: 220 },
  {
    key: 'files',
    title: 'Files',
    value: (item) => sizeOf(item) || undefined,
    numeric: true,
  },
  {
    key: 'room',
    title: 'Room',
    value: sizeOf,
    text: (item) => `${(sizeOf(item) / 1000).toFixed(1)} GB`,
    numeric: true,
  },
];

const usual = { columns, keyOf, empty: 'No computer yet' } as const;

function Tables({ data }: ShownProps) {
  return (
    <YStack gap="$5">
      <DataTable
        {...usual}
        label="Computers"
        rows={data.items}
        pageSize={8}
        sortedBy={{ key: 'files', descending: true }}
        onPress={({ title }) => showToast({ title: `${title} was pressed` })}
      />
      <DataTable
        {...usual}
        label="Only to read"
        columns={columns.slice(0, 2)}
        rows={data.items.slice(0, 3)}
      />
    </YStack>
  );
}

function BusyTables({ data }: ShownProps) {
  return (
    <YStack gap="$5">
      <DataTable {...usual} busy label="Being read again" rows={data.items.slice(0, 2)} />
      <DataTable {...usual} busy label="The first time" rows={[]} />
    </YStack>
  );
}

function TablesWithProblem({ data }: ShownProps) {
  return (
    <YStack gap="$5">
      <DataTable
        {...usual}
        label="From before"
        rows={data.items.slice(0, 2)}
        problem={data.problem}
        onRetry={nothingHappens}
      />
      <DataTable
        {...usual}
        label="Without rows"
        rows={[]}
        problem={data.problem}
        onRetry={nothingHappens}
      />
    </YStack>
  );
}

const EmptyTable = () => <DataTable {...usual} label="Nothing yet" rows={[]} />;

const pagesFrom = (count: number) => Math.ceil(count / 10);

function Paginations({ data }: ShownProps) {
  const [page, setPage] = useState(3);
  return <Pagination page={page} pages={pagesFrom(data.count) + 5} onChange={setPage} />;
}

const DisabledPagination = () => (
  <Pagination disabled label="Pages for later" page={2} pages={4} onChange={nothingHappens} />
);

const BusyPagination = () => (
  <Pagination busy label="Pages that load" page={2} pages={4} onChange={nothingHappens} />
);

export const contentTables: Family['specimens'] = [
  {
    name: 'DataTable',
    Shown: Tables,
    states: {
      disabled: 'a table shows, and a row without a press is only read',
      busy: BusyTables,
      error: TablesWithProblem,
      empty: EmptyTable,
    },
  },
  {
    name: 'Pagination',
    Shown: Paginations,
    states: {
      disabled: DisabledPagination,
      busy: BusyPagination,
      error: 'the list beside it says what failed',
      empty: 'with one page there is nothing to choose, and it draws nothing',
    },
  },
];
