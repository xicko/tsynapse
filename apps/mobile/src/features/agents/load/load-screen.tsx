import { t } from '@lingui/core/macro';
import type { ComputerLoadProblem, Node } from '@tsynapse/api';
import { Text, WithInfo } from '@tsynapse/ui';
import { ScrollView, YStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, spaceBelow } from '@/components/page-column';
import { explains } from '@/explained/explained-sheet';
import { useNodes } from '@/features/nodes/nodes-queries';
import { isMissing } from '@/hub/is-missing';
import { computerTooOld } from '@/hub/needs-update';
import { QueryView } from '@/queries/query-view';

import { NoAgentComputer } from '../computers/no-agent-computer';
import { asSentence, LeftOut } from '../left-out';
import { useComputers } from '../use-computers';

import { ComputerLoad } from './computer-load';
import { useAgentLoad } from './load-queries';
import { LoadShape } from './load-shape';
import { PauseAll } from './pause-all';
import { StopAllButton } from './stop-all';

const lookInterval = 3_000;
const aboutLoad = t`How load and limits work`;

function sentenceOf({ message, outdated }: ComputerLoadProblem): string {
  if (outdated) return computerTooOld;
  return asSentence(message);
}

const isAway = ({ connected, capabilities }: Node) => !connected && capabilities.includes('agent');

export function LoadScreen() {
  const query = useAgentLoad({ every: lookInterval });
  const { data: nodes } = useNodes();
  const { nameOf } = useComputers();

  if (query.data === undefined && isMissing(query.error)) {
    return <NeedsUpdate />;
  }
  return (
    <QueryView
      query={query}
      loading={t`Measuring for a moment…`}
      shape={<LoadShape />}
      failed={t`Could not measure`}
    >
      {({ items, problems }) => {
        const away = nodes?.filter(isAway) ?? [];
        const isEmpty = items.length + problems.length + away.length === 0;
        return (
          <ScrollView bg="$background" contentContainerStyle={{ grow: 1 }}>
            <PageColumn kind="text" grow={1} pt="$3" pb={spaceBelow} gap="$5">
              {isEmpty ? null : (
                <YStack gap="$2">
                  <PauseAll />
                  <StopAllButton />
                </YStack>
              )}
              {items.map((load) => (
                <ComputerLoad key={load.nodeId} name={nameOf(load.nodeId)} load={load} />
              ))}
              {isEmpty && nodes ? (
                <NoAgentComputer
                  nodes={nodes}
                  title={t`No computer to measure`}
                  message={t`A computer that runs Claude Code or Codex appears here.`}
                />
              ) : null}
              <LeftOut
                rows={[
                  ...problems.map((problem) => ({
                    key: problem.nodeId,
                    title: nameOf(problem.nodeId),
                    message: sentenceOf(problem),
                  })),
                  ...away.map(({ id, displayName }) => ({
                    key: id,
                    title: displayName,
                    message: t`Not connected.`,
                  })),
                ]}
              />
              {items.length > 0 ? (
                <WithInfo label={aboutLoad} onInfo={explains('load')}>
                  <Text px="$1" fontSize="$2" color="$textMuted">
                    {aboutLoad}
                  </Text>
                </WithInfo>
              ) : null}
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}
