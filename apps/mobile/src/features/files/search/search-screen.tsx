import { t } from '@lingui/core/macro';
import { EmptyState, Reveal, SearchField } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, spaceBelow } from '@/components/page-column';
import { useSettled } from '@/components/use-settled';
import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { FirstComputer } from '@/features/nodes/first-computer';
import { useNodes } from '@/features/nodes/nodes-queries';
import { SearchedComputers } from '@/features/nodes/searched-computers';
import { hostsOf, type Host } from '@/features/terminals/hosts';
import { QueryView } from '@/queries/query-view';

import { ComputerResults } from './computer-results';
import { shortestSearch } from './search-queries';

const pauseBeforeAsking = 400;

type HostsProps = { readonly hosts: readonly Host[]; readonly words: string };

function Results({ hosts, words }: HostsProps) {
  return (
    <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ grow: 1 }}>
      <PageColumn kind="list" pt="$2" pb={spaceBelow} gap="$5">
        <SearchedComputers
          hosts={hosts}
          words={words}
          renderAnswer={(node) => <ComputerResults node={node} words={words} />}
        />
      </PageColumn>
    </ScrollView>
  );
}

function Computers({ words }: { readonly words: string }) {
  const { mayWake } = useSleepers();
  return (
    <QueryView
      query={useNodes()}
      loading={t`Loading your computers…`}
      failed={t`Could not load your computers`}
    >
      {(nodes) => {
        const hosts = hostsOf(nodes, mayWake);
        if (hosts.length === 0) {
          return <FirstComputer message={t`Find any file on your computers from here.`} />;
        }
        if (words.length < shortestSearch) {
          return (
            <EmptyState
              title={t`Type a part of the name`}
              message={t`Each computer that is on searches its own files.`}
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
  const { data: nodes } = useNodes();
  const hasComputers = !nodes || hostsOf(nodes).length > 0;
  return (
    <View flex={1} bg="$background">
      <Reveal open={hasComputers}>
        <PageColumn kind="list" pt="$3" pb="$2">
          <XStack>
            <SearchField
              label={t`Search files on all computers`}
              value={typed}
              autoFocus={typed === ''}
              onChange={setTyped}
            />
          </XStack>
        </PageColumn>
      </Reveal>
      <YStack flex={1} minH={0}>
        <Computers words={words} />
      </YStack>
    </View>
  );
}
