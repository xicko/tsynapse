import { plural, t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { EmptyState, Text } from '@tsynapse/ui';
import { useQueryClient } from '@tanstack/react-query';
import { RefreshControl } from 'react-native';
import { ScrollView } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';
import { obstacleTo } from '@/features/nodes/capabilities';
import { InOrderOfAnswers } from '@/features/nodes/in-order-of-answers';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { agentKeys } from '../keys';
import { LeftOut } from '../left-out';

import { ComputerWork } from './computer-work';

const noAgents = { title: 'No agents', help: '' };

const itself = (node: Node) => node;

const isForAgents = ({ capabilities, withheldCapabilities }: Node) =>
  capabilities.includes('agent') ||
  withheldCapabilities.some(({ capability }) => capability === 'agent');

function sorted(nodes: readonly Node[]) {
  const asked = nodes
    .filter((node) => !node.leftTailnet && isForAgents(node))
    .map((node) => ({ node, obstacle: obstacleTo(node, 'agent', noAgents) }));
  return {
    here: asked.filter(({ obstacle }) => obstacle === undefined).map(({ node }) => node),
    away: asked.flatMap(({ node, obstacle }) =>
      obstacle ? [{ key: node.id, title: node.displayName, message: `${obstacle.title}.` }] : [],
    ),
  };
}

export function UnpushedScreen() {
  const query = useNodes();
  const client = useQueryClient();
  const { refreshing, refresh } = useManualRefresh(() =>
    Promise.all([
      query.refetch(),
      client.refetchQueries({ queryKey: agentKeys.unpushed, type: 'active' }),
    ]),
  );
  return (
    <QueryView
      query={query}
      loading="Loading your computers…"
      failed="Could not load your computers"
    >
      {(nodes) => {
        const { here, away } = sorted(nodes);
        return (
          <ScrollView
            testID="unpushed"
            bg="$background"
            contentContainerStyle={{ grow: 1 }}
            refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          >
            <PageColumn kind="text" grow={1} pt="$3" pb={spaceBelow} gap="$5">
              {here.length + away.length === 0 ? (
                <EmptyState
                  title="No computer to look at"
                  message="A computer that runs Claude Code or Codex appears here."
                />
              ) : null}
              <InOrderOfAnswers
                looking={(names) => t`Looking at ${names}…`}
                looked={(count) =>
                  plural(count, { one: 'Looked at # computer', other: 'Looked at # computers' })
                }
                items={here}
                computerOf={itself}
                renderItem={(node) => <ComputerWork node={node} />}
                after={
                  <>
                    <LeftOut rows={away} />
                    {here.length > 0 ? (
                      <Text px="$1" fontSize="$2" color="$textMuted">
                        Work that is only on one computer, in its folders for agents. No remote is
                        asked.
                      </Text>
                    ) : null}
                  </>
                }
              />
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}
