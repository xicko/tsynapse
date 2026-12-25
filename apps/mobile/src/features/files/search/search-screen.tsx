import { EmptyState, Reveal, SearchField } from '@tsynapse/ui';
import { useIsFocused, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf, type Host } from '@/features/terminals/hosts';
import { QueryView } from '@/queries/query-view';

import { ComputerResults } from './computer-results';
import { NotSearched } from './not-searched';
import { shortestSearch } from './search-queries';

const pauseBeforeAsking = 400;

function useFirstOrder(hosts: readonly Host[]): readonly Host[] {
  const [known, setKnown] = useState<readonly string[]>([]);
  const added = hosts.map(({ node }) => node.id).filter((id) => !known.includes(id));
  const order = added.length > 0 ? [...known, ...added] : known;
  if (order !== known) setKnown(order);
  return order.flatMap((id) => hosts.find(({ node }) => node.id === id) ?? []);
}

type HostsProps = { readonly hosts: readonly Host[]; readonly words: string };

function Results({ hosts, words }: HostsProps) {
  const inOrder = useFirstOrder(hosts);
  const [searchedAtFirst] = useState(
    () => new Set(hosts.flatMap(({ node, obstacle }) => (obstacle ? [] : [node.id]))),
  );
  return (
    <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ grow: 1 }}>
      <PageColumn kind="list" pt="$2" pb={spaceBelow} gap="$5">
        {inOrder.map(({ node, obstacle }) => (
          <Reveal
            key={node.id}
            open={obstacle === undefined}
            appears={!searchedAtFirst.has(node.id)}
            follows
            inGap="$5"
          >
            <ComputerResults node={node} words={words} />
          </Reveal>
        ))}
        <NotSearched hosts={inOrder} here={useIsFocused()} />
      </PageColumn>
    </ScrollView>
  );
}

function Computers({ words }: { readonly words: string }) {
  const { mayWake } = useSleepers();
  return (
    <QueryView
      query={useNodes()}
      loading="Loading your computers…"
      failed="Could not load your computers"
    >
      {(nodes) => {
        const hosts = hostsOf(nodes, mayWake);
        if (hosts.length === 0) {
          return (
            <EmptyState
              title="No computers yet"
              message="Run tsyn node on a computer and it is searched here."
            />
          );
        }
        if (words.length < shortestSearch) {
          return (
            <EmptyState
              title="Type a part of the name"
              message="Each computer that is on looks into its own list of files. The hub keeps nothing of it."
            />
          );
        }
        return <Results hosts={hosts} words={words} />;
      }}
    </QueryView>
  );
}

export function SearchScreen() {
  const address = useLocalSearchParams();
  const [typed, setTyped] = useState(() => textIn(address, 'q') ?? '');
  const words = useSettled(typed.trim(), pauseBeforeAsking);
  useKeepInAddress({ q: words || undefined });
  return (
    <View flex={1} bg="$background">
      <PageColumn kind="list" pt="$3" pb="$2">
        <XStack>
          <SearchField
            label="Search files on all computers"
            value={typed}
            autoFocus={typed === ''}
            onChange={setTyped}
          />
        </XStack>
      </PageColumn>
      <YStack flex={1} minH={0}>
        <Computers words={words} />
      </YStack>
    </View>
  );
}
