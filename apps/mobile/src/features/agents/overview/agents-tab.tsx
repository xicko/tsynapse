import { scale, type PageTab } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { isForAgents } from '@/features/nodes/capabilities';
import { AddComputerButton } from '@/features/nodes/first-computer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useContentSize } from '@/navigation/layout-store';
import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';
import { useNow } from '@/time/use-now';

import { PausedLine } from '../load/paused-line';
import { AskPart } from '../questions/ask-box';
import { ChosenFilters } from '../search/chosen-filters';
import { isNarrowed, type SessionFilter } from '../search/session-filter';

import { OverviewRowView } from './overview-row-view';
import type { OverviewRow } from './overview-rows';
import { PartLines } from './part-lines';
import { ProjectsShape } from './projects-shape';
import { useAgentRows } from './use-agent-rows';

const minColumnWidth = 360;
const minute = 60_000;
const edge = scale.space[2];

type AgentsTabProps<Name extends string> = {
  readonly parts: readonly PageTab<Name>[];
  readonly onOpen: (name: Name) => void;
  readonly typed: string;
  readonly search: string;
  readonly filter: SessionFilter;
  readonly onFilter: (filter: SessionFilter) => void;
  readonly requests: ShownItem;
  readonly sessions: ShownItem;
  readonly projects: ShownItem;
  readonly conversations: ShownItem;
};

export function AgentsTab<Name extends string>({
  parts,
  onOpen,
  typed,
  search,
  filter,
  onFilter,
  ...shown
}: AgentsTabProps<Name>) {
  const { width } = useContentSize();
  const now = useNow(minute);
  const columns = Math.max(1, Math.floor(width / minColumnWidth));
  const list = useAgentRows({ search, filter, columns, now, shown: shown.sessions.shown });
  const { data: nodes } = useNodes();
  const isEmpty = typed === '' && !isNarrowed(filter) && list.query.data?.length === 0;
  const isBare = isEmpty && nodes !== undefined && !nodes.some(isForAgents);
  const isFirst = isBare && nodes.length === 0;
  return (
    <QueryList<OverviewRow>
      {...list}
      empty={isFirst ? { ...list.empty, step: <AddComputerButton /> } : list.empty}
      testID="agents-list"
      headerStays
      gap={0}
      edge={edge}
      header={
        <YStack gap="$2">
          <ChosenFilters filter={filter} onFilter={onFilter} />
          {typed === '' && !isNarrowed(filter) ? <PartLines parts={parts} onOpen={onOpen} /> : null}
          <AskPart />
          <PausedLine />
        </YStack>
      }
      keyOf={({ key }) => key}
      renderItem={(row) => <OverviewRowView {...shown} row={row} columns={columns} now={now} />}
      minColumnWidth={Infinity}
      shape={<ProjectsShape columns={columns} />}
      shapes={1}
    />
  );
}
