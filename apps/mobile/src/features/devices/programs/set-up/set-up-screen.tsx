import type { Node, RememberedComputer } from '@tsynapse/api';
import { SquareTerminal } from '@tamagui/lucide-icons';
import { Button, Card, EmptyState, LoadingState, Reveal } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, Text, View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { BottomBar, PageWithBar } from '@/features/agents/bottom-bar';
import { obstacleTo } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';

import { ProgramList } from '../program-list';
import { usePrograms, useProgramsNow, useRememberedComputers } from '../programs-queries';
import { noProgram, notOffered } from '../programs-words';
import { OfferList } from './offer-list';
import { byHand, chosenFrom, offersFor, sourcesFor } from './set-up-plan';
import { installLabel } from './set-up-words';
import { SourceChoice } from './source-choice';
import { useInstall, type Lack } from './use-install';

type LackCardProps = { readonly lack: Lack; readonly onInstallHomebrew: () => void };

function LackCard({ lack, onInstallHomebrew }: LackCardProps) {
  return (
    <Card gap="$3">
      <Text role="alert" fontWeight="500">
        {lack.message}
      </Text>
      {lack.isHomebrew ? (
        <>
          <Text fontSize="$2" color="$textMuted">
            Its own installer asks for your password and takes some minutes. The command is typed
            into a terminal, and you start it there with Enter. Come back here afterwards.
          </Text>
          <XStack>
            <Button look="outline" icon={SquareTerminal} onPress={onInstallHomebrew}>
              Install Homebrew first
            </Button>
          </XStack>
        </>
      ) : null}
    </Card>
  );
}

type SetUpProps = { readonly node: Node; readonly sources: readonly RememberedComputer[] };

function SetUp({ node, sources }: SetUpProps) {
  const [picked, setPicked] = useState<string>();
  const [skipped, setSkipped] = useState<ReadonlySet<string>>(new Set());
  const chosen = sources.find(({ deviceId }) => deviceId === picked) ?? sources[0];
  const source = usePrograms(chosen?.deviceId ?? '');
  const known = usePrograms(node.id);
  const there = useProgramsNow(node.id);
  const { install, installHomebrew, lack, busy } = useInstall(node);
  if (!chosen) return null;

  const target = there.data ?? known.data;
  const offers = source.data ? offersFor(source.data, target) : [];
  const left = source.data ? byHand(source.data, target) : [];
  const lists = chosenFrom(offers, skipped);
  const count = lists.reduce((sum, { packages }) => sum + packages.length, 0);
  const skip = (keys: readonly string[], isSkipped: boolean) =>
    setSkipped((before) => {
      const after = new Set(before);
      for (const key of keys) {
        if (isSkipped) after.add(key);
        else after.delete(key);
      }
      return after;
    });

  return (
    <PageWithBar>
      <ScrollView flex={1} contentContainerStyle={{ grow: 1 }}>
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
          <Text color="$textMuted">
            {`Choose what ${node.displayName} gets from another computer. Settings and logins do not come along.`}
          </Text>
          <SourceChoice sources={sources} chosen={chosen} onChoose={setPicked} />
          <QueryView
            query={source}
            fits="content"
            loading="Loading the programs…"
            failed="Could not load the programs"
          >
            {() => (
              <YStack gap="$5">
                {offers.map((offer) => (
                  <OfferList
                    key={`${chosen.deviceId}:${offer.manager}`}
                    offer={offer}
                    skipped={skipped}
                    onSkip={skip}
                  />
                ))}
                {left.length > 0 ? (
                  <ProgramList
                    title={`Install by hand · ${left.length}`}
                    note="These came without a package manager, so the command below leaves them out."
                    packages={left}
                  />
                ) : null}
              </YStack>
            )}
          </QueryView>
        </PageColumn>
      </ScrollView>
      <BottomBar>
        <Reveal open={lack !== undefined}>
          {lack ? <LackCard lack={lack} onInstallHomebrew={() => void installHomebrew()} /> : null}
        </Reveal>
        <Text fontSize="$2" color="$textMuted">
          {there.isFetching
            ? `Looking what ${node.displayName} has already…`
            : 'A terminal opens with the command. It starts when you press Enter there.'}
        </Text>
        <Button
          look="primary"
          icon={SquareTerminal}
          busy={busy}
          disabled={count === 0}
          onPress={() => void install(lists)}
        >
          {installLabel(count)}
        </Button>
      </BottomBar>
    </PageWithBar>
  );
}

export function SetUpScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const nodes = useNodes();
  const remembered = useRememberedComputers();
  const node = nodes.data?.find(({ id }) => id === deviceId);
  const obstacle = node ? obstacleTo(node, 'terminal', notOffered) : noProgram;
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={remembered}
        loading="Loading the lists…"
        failed="Could not load the lists of the computers"
      >
        {(computers) => {
          if (!nodes.data) return <LoadingState message="Loading computers…" />;
          if (!node || obstacle) {
            return <EmptyState title={obstacle?.title ?? ''} message={obstacle?.help ?? ''} />;
          }
          const sources = sourcesFor(node, computers);
          return sources.length > 0 ? (
            <SetUp node={node} sources={sources} />
          ) : (
            <EmptyState
              title="No list to choose from"
              message="The hub remembers no other computer with the same system."
            />
          );
        }}
      </QueryView>
    </View>
  );
}
