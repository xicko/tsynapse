import type { AgentAccountPlace, AgentAccountProblem, Node } from '@tsynapse/api';
import { RefreshCw } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { RefreshControl } from 'react-native';
import { ScrollView, Text, XStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, spaceBelow } from '@/components/page-column';
import { useNodes } from '@/features/nodes/nodes-queries';
import { computerTooOld } from '@/hub/needs-update';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { TokenDays, TokenDaysOfAll } from '../days/token-days';
import { asSentence, LeftOut } from '../left-out';
import { providerName } from '../names';
import { useAppVisible } from '../sessions/use-app-visible';
import { useComputers } from '../use-computers';

import { AccountCard } from './account-card';
import { useAccountsPage } from './account-queries';
import { AccountsShape } from './accounts-shape';
import { notAsked, whyWithout } from './limit-words';

function sentenceOf({ message, outdated }: AgentAccountProblem): string {
  if (outdated) return computerTooOld;
  return asSentence(message);
}

type WithoutProps = {
  readonly places: readonly AgentAccountPlace[];
  readonly problems: readonly AgentAccountProblem[];
  readonly away: readonly Node[];
  readonly nameOf: (nodeId: string) => string;
};

function Without({ places, problems, away, nameOf }: WithoutProps) {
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
          message: 'Not connected. It is asked when it is on.',
        })),
      ]}
    />
  );
}

export function AccountsScreen() {
  const isVisible = useAppVisible();
  const looks = useIsFocused() && isVisible;
  const { query, problems, isTooOld, isAsking, ask } = useAccountsPage(looks);
  const { data: nodes } = useNodes();
  const { nameOf } = useComputers();
  const now = useNow();
  const { refreshing, refresh } = useManualRefresh(ask);

  if (isTooOld) {
    return <NeedsUpdate />;
  }
  return (
    <QueryView
      query={query}
      loading="Loading accounts…"
      shape={<AccountsShape />}
      failed="Could not load accounts"
    >
      {({ items, without }) => {
        const places = [...without, ...items.flatMap((account) => account.places)];
        const away = notAsked(nodes ?? [], places);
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
              {items.length > 0 ? (
                <TokenDays>
                  <TokenDaysOfAll />
                </TokenDays>
              ) : null}
              {isEmpty && !isAsking ? (
                <EmptyState
                  title="No accounts yet"
                  message="Log in to Claude Code or Codex on a computer that runs agents."
                />
              ) : null}
              <Without places={without} problems={problems} away={away} nameOf={nameOf} />
            </PageColumn>
          </ScrollView>
        );
      }}
    </QueryView>
  );
}
