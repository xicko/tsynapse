import type { ComputerLoadProblem, Node } from '@tsynapse/api';
import { EmptyState } from '@tsynapse/ui';
import { ScrollView, Text } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';
import { useNodes } from '@/features/nodes/nodes-queries';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';

import { asSentence, LeftOut } from '../left-out';
import { useComputers } from '../use-computers';

import { ComputerLoad } from './computer-load';
import { useAgentLoad } from './load-queries';
import { PauseAll } from './pause-all';

const lookInterval = 3_000;

function sentenceOf({ message, outdated }: ComputerLoadProblem): string {
  if (outdated) return 'tsynapse on this computer is too old to measure this. Update it there.';
  return asSentence(message);
}

const isAway = ({ connected, capabilities }: Node) => !connected && capabilities.includes('agent');

export function LoadScreen() {
  const query = useAgentLoad({ every: lookInterval });
  const { data: nodes = [] } = useNodes();
  const { nameOf } = useComputers();

  if (query.data === undefined && isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which does not measure agents yet."
      />
    );
  }
  return (
    <QueryView query={query} loading="Measuring for a moment…" failed="Could not measure">
      {({ items, problems }) => {
        const away = nodes.filter(isAway);
        const isEmpty = items.length + problems.length + away.length === 0;
        return (
          <ScrollView bg="$background" contentContainerStyle={{ grow: 1 }}>
            <PageColumn kind="text" pt="$3" pb={spaceBelow} gap="$5">
              {isEmpty ? null : <PauseAll />}
              {items.map((load) => (
                <ComputerLoad key={load.nodeId} name={nameOf(load.nodeId)} load={load} />
              ))}
              {isEmpty ? (
                <EmptyState
                  title="No computer to measure"
                  message="A computer that runs Claude Code or Codex appears here."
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
                    message: 'Not connected.',
                  })),
                ]}
              />
              {items.length > 0 ? (
                <Text px="$1" fontSize="$2" color="$textMuted">
                  100% is the whole computer with every processor at work. An agent counts with
                  everything it started, also builds that run on by themselves. What runs in Docker
                  counts as everything else.
                </Text>
              ) : null}
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}
