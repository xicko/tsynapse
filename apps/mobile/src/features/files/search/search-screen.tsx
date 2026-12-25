import { EmptyState, SearchField } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { LeftOut } from '@/features/agents/left-out';
import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf } from '@/features/terminals/hosts';
import { QueryView } from '@/queries/query-view';

import { ComputerResults } from './computer-results';
import { shortestSearch } from './search-queries';

const pauseBeforeAsking = 400;

function Computers({ words }: { readonly words: string }) {
  return (
    <QueryView
      query={useNodes()}
      loading="Loading your computers…"
      failed="Could not load your computers"
    >
      {(nodes) => {
        const hosts = hostsOf(nodes);
        const asked = hosts.flatMap(({ node, obstacle }) => (obstacle ? [] : [node]));
        const others = hosts.flatMap(({ node, obstacle }) =>
          obstacle ? [{ node, obstacle }] : [],
        );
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
        return (
          <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ grow: 1 }}>
            <PageColumn kind="list" pt="$2" pb={spaceBelow} gap="$5">
              {asked.map((node) => (
                <ComputerResults key={node.id} node={node} words={words} />
              ))}
              <LeftOut
                label="Not searched"
                rows={others.map(({ node, obstacle: { title, help } }) => ({
                  key: node.id,
                  title: node.displayName,
                  message: `${title}. ${help}`,
                }))}
              />
            </PageColumn>
          </ScrollView>
        );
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
