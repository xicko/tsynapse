import { t } from '@lingui/core/macro';
import { SearchField } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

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
  return (
    <QueryList<OverviewRow>
      {...list}
      testID="agents-list"
      headerStays
      header={
        <YStack gap="$2" mt="$-1">
          <XStack gap="$2">
            <SearchField label={t`Search agents`} value={typed} onChange={onType} />
            <AskButton />
          </XStack>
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
