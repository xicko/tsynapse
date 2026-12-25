import type { AgentAccountPlace, AgentAccountProblem, Node } from '@tsynapse/api';
import { RefreshCw } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { RefreshControl } from 'react-native';
import { ScrollView, Text, XStack } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { asSentence, LeftOut } from '../left-out';
import { providerName } from '../names';
import { useAppVisible } from '../sessions/use-app-visible';

import { AccountCard } from './account-card';
import { useAccountsPage } from './account-queries';
import { notAsked, whyWithout } from './limit-words';

function sentenceOf({ message, outdated }: AgentAccountProblem): string {
  if (outdated) return 'tsynapse on this computer is too old to tell limits. Update it there.';
  return asSentence(message);
}

type WithoutProps = {
  readonly places: readonly AgentAccountPlace[];
  readonly problems: readonly AgentAccountProblem[];
  readonly away: readonly Node[];
  readonly nodes: readonly Node[];
};

function Without({ places, problems, away, nodes }: WithoutProps) {
  const nameOf = (nodeId: string) =>
    nodes.find(({ id }) => id === nodeId)?.displayName ?? 'Unknown computer';
  return (
    <LeftOut
      rows={[
        ...places.map((place) => ({
          key: `${place.nodeId} ${place.provider}`,
          title: `${providerName(place.provider)} on ${nameOf(place.nodeId)}`,
          message: whyWithout(place),
        })),
        ...problems.map((problem) => ({
          key: problem.nodeId,
          title: nameOf(problem.nodeId),
          message: sentenceOf(problem),
        })),
        ...away.map(({ id, displayName }) => ({
          key: id,
          title: displayName,
          message: 'Not connected. Its accounts are asked for when it is on.',
        })),
      ]}
    />
  );
}

export function AccountsScreen() {
  const isVisible = useAppVisible();
  const looks = useIsFocused() && isVisible;
  const { query, problems, isTooOld, isAsking, ask } = useAccountsPage(looks);
  const { data: nodes = [] } = useNodes();
  const now = useNow();
  const { refreshing, refresh } = useManualRefresh(ask);

  if (isTooOld) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which does not know the limits of accounts yet."
      />
    );
  }
  return (
    <QueryView query={query} loading="Loading accounts…" failed="Could not load accounts">
      {({ items, without }) => {
        const places = [...without, ...items.flatMap((account) => account.places)];
        const away = notAsked(nodes, places);
        const isEmpty = items.length + without.length + problems.length + away.length === 0;
        return (
          <ScrollView
            bg="$background"
            contentContainerStyle={{ grow: 1 }}
            refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          >
            <PageColumn kind="text" pt="$2" pb={spaceBelow} gap="$3">
              <XStack items="center" justify="space-between" gap="$3" pl="$1">
                <Text shrink={1} fontSize="$2" color="$textMuted" aria-live="polite">
                  {isAsking ? 'Asking your computers…' : 'Times are in your time zone.'}
                </Text>
                <Button look="outline" icon={RefreshCw} disabled={isAsking} onPress={refresh}>
                  Read again
                </Button>
              </XStack>
              {items.map((account) => (
                <AccountCard key={account.id} account={account} nodes={nodes} now={now} />
              ))}
              {isEmpty && !isAsking ? (
                <EmptyState
                  title="No accounts yet"
                  message="Log in to Claude Code or Codex on a computer that runs agents, and its limits appear here."
                />
              ) : null}
              <Without places={without} problems={problems} away={away} nodes={nodes} />
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}
