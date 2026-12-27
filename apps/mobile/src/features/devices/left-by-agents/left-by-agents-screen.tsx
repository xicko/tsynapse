import type { AgentLeftoverList, Node } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import { EmptyState, Row, showMenu } from '@tsynapse/ui';
import { FirstRows } from '@tsynapse/ui/show/first-rows';
import { useLocalSearchParams } from 'expo-router';
import { RefreshControl } from 'react-native';
import { ScrollView, Text, View } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useSettings } from '@/features/settings/settings-queries';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { ComputerName } from '../computer-name';

import { useLeftByAgents } from './left-by-agents-queries';
import { detailOf, inOrder, nameOf, sizeText, summaryOf } from './left-by-agents-words';
import { RemovedWorktrees } from './removed-worktrees';
import { useLeftMenu } from './use-left-menu';

const noAgents: Obstacle = {
  title: 'No agents work there',
  help: 'A computer with Claude Code or Codex shows here what they left.',
};

const fewWorktrees = 10;

const goesByItself =
  'A finished worktree of an agent goes by itself after a quiet day. Everything else stays.';

type WorktreesProps = { readonly node: Node; readonly list: AgentLeftoverList };

function AboutWorktrees({ node, list }: WorktreesProps) {
  const { settings } = useSettings();
  const isRemoving = settings?.removeDoneWorktrees === true && node.os !== 'windows';
  return (
    <Text px="$1" fontSize="$2" color="$textMuted">
      {[
        list.items.length > 0
          ? 'These are the Git worktrees in its folders for agents.'
          : 'There is no worktree in its folders for agents now.',
        ...(settings ? [isRemoving ? goesByItself : 'Nothing here is deleted by itself.'] : []),
        ...(list.complete ? [] : ['There was more than the computer could look at.']),
      ].join(' ')}
    </Text>
  );
}

function Worktrees({ node, list }: WorktreesProps) {
  const now = useNow();
  const menuOf = useLeftMenu(node);
  if (list.items.length === 0) return null;
  return (
    <FirstRows items={inOrder(list)} few={fewWorktrees}>
      {(left) => {
        const actions = menuOf(left);
        const name = nameOf(left);
        return (
          <Row
            key={left.folder}
            icon={Folder}
            title={name}
            titleLines={2}
            detail={detailOf(left, now)}
            label={[name, sizeText(left), detailOf(left, now)].filter(Boolean).join(', ')}
            trailing={
              <Text fontSize="$2" color="$textMuted">
                {sizeText(left)}
              </Text>
            }
            actions={actions}
            onPress={(event) => showMenu(name, actions, event)}
          />
        );
      }}
    </FirstRows>
  );
}

function LeftOn({ node }: { readonly node: Node }) {
  const obstacle = obstacleTo(node, 'agent', noAgents);
  const query = useLeftByAgents(node.id, obstacle === undefined);
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  if (obstacle) return <EmptyState title={obstacle.title} message={obstacle.help} />;
  return (
    <QueryView query={query} loading="Looking for worktrees…" failed="Could not look for worktrees">
      {(list) => (
        <ScrollView
          contentContainerStyle={{ grow: 1 }}
          refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
        >
          <PageColumn kind="text" flex={1} pt={pageEdge} pb={spaceBelow} gap="$4">
            <ComputerName deviceId={node.id} summary={summaryOf(list)} />
            <Worktrees node={node} list={list} />
            <AboutWorktrees node={node} list={list} />
            <RemovedWorktrees node={node} removed={list.removed ?? []} />
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}

export function LeftByAgentsScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const query = useNodes();
  return (
    <View flex={1} bg="$background">
      <QueryView query={query} loading="Loading the computer…" failed="Could not load the computer">
        {(nodes) => {
          const node = nodes.find(({ id }) => id === deviceId);
          return node ? (
            <LeftOn node={node} />
          ) : (
            <EmptyState title={noAgents.title} message={noAgents.help} />
          );
        }}
      </QueryView>
    </View>
  );
}
