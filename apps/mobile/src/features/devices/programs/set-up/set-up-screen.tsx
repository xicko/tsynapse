import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { SquareTerminal } from '@tamagui/lucide-icons';
import { Button, Card, EmptyState, Reveal, Text } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { Fragment, useState } from 'react';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { BottomBar, PageWithBar } from '@/features/agents/bottom-bar';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';
import { together } from '@/queries/together';

import { ProgramList } from '../program-list';
import { usePrograms, useProgramsNow, useRememberedComputers } from '../programs-queries';
import { obstacleAt } from '../programs-words';
import { OfferList } from './offer-list';
import { FolderOffers } from './folder-offers';
import { ProjectOffers } from './project-offers';
import { byHand, chosenFrom, offersFor, type Source, sourcesFor } from './set-up-plan';
import { installLabel } from './set-up-words';
import { SettingOffers } from './setting-offers';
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
          <Text
            fontSize="$2"
            color="$textMuted"
          >{t`It opens in a terminal and asks for your password. Come back here afterwards.`}</Text>
          <XStack>
            <Button
              look="outline"
              icon={SquareTerminal}
              onPress={onInstallHomebrew}
            >{t`Install Homebrew first`}</Button>
          </XStack>
        </>
      ) : null}
    </Card>
  );
}

type SetUpProps = { readonly node: Node; readonly sources: readonly Source[] };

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
  const programs = chosen.remembered ? source.data : undefined;
  const offers = programs ? offersFor(programs, target) : [];
  const left = programs ? byHand(programs, target) : [];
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
            {t`Choose what ${{ displayName: node.displayName }} gets from another computer. Logins, passwords and keys are never copied.`}
          </Text>
          <SourceChoice sources={sources} chosen={chosen} onChoose={setPicked} />
          <Fragment key={chosen.deviceId}>
            <ProjectOffers node={node} source={chosen.deviceId} />
            <SettingOffers node={node} source={chosen.deviceId} />
            <FolderOffers node={node} source={chosen.deviceId} />
          </Fragment>
          <QueryView
            query={source}
            fits="content"
            loading={t`Loading the programs…`}
            failed={t`Could not load the programs`}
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
                    title={t`Install by hand · ${{ count: left.length }}`}
                    note={t`These came without a package manager, so the command below leaves them out.`}
                    packages={left}
                  />
                ) : null}
              </YStack>
            )}
          </QueryView>
        </PageColumn>
      </ScrollView>
      <Reveal open={chosen.remembered !== undefined}>
        <BottomBar>
          <Reveal open={lack !== undefined}>
            {lack ? (
              <LackCard lack={lack} onInstallHomebrew={() => void installHomebrew()} />
            ) : null}
          </Reveal>
          <Reveal open={there.isFetching}>
            <Text fontSize="$2" color="$textMuted">
              {t`Looking what ${{ displayName: node.displayName }} has already…`}
            </Text>
          </Reveal>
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
      </Reveal>
    </PageWithBar>
  );
}

export function SetUpScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const query = together({ nodes: useNodes(), computers: useRememberedComputers() });
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={query}
        loading={t`Loading the lists…`}
        failed={t`Could not load the lists of the computers`}
      >
        {({ nodes, computers }) => {
          const node = nodes.find(({ id }) => id === deviceId);
          const obstacle = obstacleAt(deviceId, nodes);
          if (!node || obstacle) {
            return <EmptyState title={obstacle?.title ?? ''} message={obstacle?.help ?? ''} />;
          }
          const sources = sourcesFor(node, computers, nodes);
          return sources.length > 0 ? (
            <SetUp node={node} sources={sources} />
          ) : (
            <EmptyState
              title={t`No other computer`}
              message={t`The hub knows no other computer that this one could be like.`}
            />
          );
        }}
      </QueryView>
    </View>
  );
}
