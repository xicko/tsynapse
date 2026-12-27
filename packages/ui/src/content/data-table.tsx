import { SmoothHeight } from '../components/reveal';
import { whenLoaded } from '../components/when-loaded';

import { InsteadOfRows } from './shown/instead';
import type { Column } from './table/columns';
import type { WholeTableProps, WithTableProps } from './table/whole-table';

export type { Column };

const WithTableWhenLoaded = whenLoaded<WithTableProps>(
  async () => (await import('./table/whole-table')).WithTable,
  ({ empty }) => <InsteadOfRows busy problem={undefined} empty={empty} onRetry={undefined} />,
);

export function DataTable<Row extends object>(props: WholeTableProps<Row>) {
  return (
    <SmoothHeight>
      <WithTableWhenLoaded empty={props.empty}>
        {(Table) => <Table {...props} />}
      </WithTableWhenLoaded>
    </SmoothHeight>
  );
}
