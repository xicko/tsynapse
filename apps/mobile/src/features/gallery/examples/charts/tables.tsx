import { showToast, Text } from '@tsynapse/ui';
import { type Column, DataTable } from '@tsynapse/ui/content/data-table';
import { Sideways } from '@tsynapse/ui/content/sideways';
import { YStack } from 'tamagui';

import type { SomeExamples } from '../../catalog';
import { nothingHappens, type ShownProps } from '../../example';
import type { MockItem } from '../../mock-data';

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

const WideLine = ({ data }: ShownProps) => (
  <Sideways label="Command">
    <Text whiteSpace="nowrap">{`${data.text} ${data.text}`}</Text>
  </Sideways>
);

export const tables = {
  DataTable: {
    Shown: Tables,
    states: {
      disabled: 'a table shows, and a row without a press is only read',
      busy: BusyTables,
      error: TablesWithProblem,
      empty: EmptyTable,
    },
  },
  Sideways: { Shown: WideLine, states: 'only shows' },
} satisfies SomeExamples<'charts'>;
