import { scale } from '@tsynapse/ui';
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
import { SearchBar } from '../search/search-bar';
import { isNarrowed, type SessionFilter } from '../search/session-filter';

import { OverviewRowView } from './overview-row-view';
import type { OverviewRow } from './overview-rows';
import { ProjectsShape } from './projects-shape';
import { useAgentRows } from './use-agent-rows';

const minColumnWidth = 360;
const minute = 60_000;
const betweenRows = scale.space[1];

type AgentsTabProps = {
  readonly typed: string;
  readonly search: string;
  readonly filter: SessionFilter;
  readonly onType: (text: string) => void;
  readonly onFilter: (filter: SessionFilter) => void;
  readonly requests: ShownItem;
  readonly sessions: ShownItem;
  readonly projects: ShownItem;
  readonly conversations: ShownItem;
};

export function AgentsTab({ typed, search, filter, onType, onFilter, ...shown }: AgentsTabProps) {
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
      gap={betweenRows}
      header={
        <YStack gap="$2" mt="$-1">
          {isBare ? null : (
            <SearchBar typed={typed} filter={filter} onType={onType} onFilter={onFilter} />
          )}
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
