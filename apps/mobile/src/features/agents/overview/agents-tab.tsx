import { t } from '@lingui/core/macro';
import { SearchField } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { isForAgents } from '@/features/nodes/capabilities';
import { AddComputerButton } from '@/features/nodes/first-computer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useContentSize } from '@/navigation/layout-store';
import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';
import { useNow } from '@/time/use-now';

import { PausedLine } from '../load/paused-line';
import { AskButton, AskPart } from '../questions/ask-box';

import { OverviewRowView } from './overview-row-view';
import type { OverviewRow } from './overview-rows';
import { ProjectsShape } from './projects-shape';
import { useAgentRows } from './use-agent-rows';

const minColumnWidth = 360;
const minute = 60_000;

type AgentsTabProps = {
  readonly typed: string;
  readonly search: string;
  readonly onType: (text: string) => void;
  readonly requests: ShownItem;
  readonly sessions: ShownItem;
  readonly projects: ShownItem;
  readonly conversations: ShownItem;
};

export function AgentsTab({ typed, search, onType, ...shown }: AgentsTabProps) {
  const { width } = useContentSize();
  const now = useNow(minute);
  const columns = Math.max(1, Math.floor(width / minColumnWidth));
  const list = useAgentRows({ search, columns, now, shown: shown.sessions.shown });
  const { data: nodes } = useNodes();
  const isEmpty = typed === '' && list.query.data?.length === 0;
  const isBare = isEmpty && nodes !== undefined && !nodes.some(isForAgents);
  const isFirst = isBare && nodes.length === 0;
  return (
    <QueryList<OverviewRow>
      {...list}
      empty={isFirst ? { ...list.empty, step: <AddComputerButton /> } : list.empty}
      testID="agents-list"
      headerStays
      header={
        <YStack gap="$2" mt="$-1">
          {isBare ? null : (
            <XStack gap="$2">
              <SearchField label={t`Search agents`} value={typed} onChange={onType} />
              <AskButton />
            </XStack>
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
