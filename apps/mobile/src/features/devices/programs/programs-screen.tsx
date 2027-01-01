import { t } from '@lingui/core/macro';
import type { DevicePackages } from '@tsynapse/api';
import { Copy, RefreshCw } from '@tamagui/lucide-icons';
import { EmptyState, QuietButton, SearchField, Text } from '@tsynapse/ui';
import { QuietActions, type QuietAction } from '@tsynapse/ui/content/quiet-actions';
import { router, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, View, XStack, YStack } from 'tamagui';

import { QuietButton, QuietButtons } from '@/components/quiet-button';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import type { Obstacle } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { ComputerName } from '../computer-name';
import { usePrograms, useReadPrograms, useRememberedComputers } from './programs-queries';
import { ProgramList } from './program-list';
import { ProgramsShape } from './programs-shape';
import {
  countOf,
  listsOf,
  obstacleAt,
  summaryOf,
  titleOf,
  troubleOf,
  withWords,
} from './programs-words';
import { sourcesFor } from './set-up/set-up-plan';

const searchedFrom = 20;

function ReadButton({ deviceId, label }: { readonly deviceId: string; readonly label: string }) {
  const reading = useReadPrograms(deviceId);
  return (
    <QuietButton icon={RefreshCw} busy={reading.isPending} onPress={() => reading.mutate()}>
      {label}
    </QuietButton>
  );
}

function useSetUp(deviceId: string): readonly QuietAction[] {
  const node = useNodes().data?.find(({ id }) => id === deviceId);
  const { data: remembered = [] } = useRememberedComputers();
  if (!node || sourcesFor(node, remembered).length === 0) return [];
  return [
    {
      name: 'set-up',
      words: t`Set up like another computer`,
      icon: Copy,
      run: () => router.push({ pathname: '/devices/set-up/[deviceId]', params: { deviceId } }),
    },
  ];
}

type ProgramsProps = {
  readonly deviceId: string;
  readonly programs: DevicePackages;
  readonly obstacle: Obstacle | undefined;
};

function Programs({ deviceId, programs, obstacle }: ProgramsProps) {
  const setUp = useSetUp(deviceId);
  const now = useNow();
  const [typed, setTyped] = useState('');
  const words = typed.trim();
  const lists = listsOf(programs);
  const found = withWords(lists, words);
  return (
    <YStack gap="$5">
      <YStack gap="$3">
        {obstacle ? (
          <Text fontSize="$2" color="$textMuted">
            {t`${{ title: obstacle.title }}, so this is the list that the hub remembers.`}
          </Text>
        ) : (
          <QuietActions more={t`More`} actions={setUp}>
            <ReadButton deviceId={deviceId} label={t`Read again`} />
          </QuietActions>
        )}
        {countOf(lists) > searchedFrom ? (
          <XStack>
            <SearchField label={t`Find a program`} value={typed} onChange={setTyped} />
          </XStack>
        ) : null}
      </YStack>
      {found.map((list) => (
        <ProgramList
          key={list.manager}
          title={titleOf(list)}
          packages={list.packages}
          trouble={troubleOf(list, programs, now)}
          whole={words !== ''}
        />
      ))}
      {words && found.length === 0 ? (
        <Text role="status" px="$1" color="$textMuted">{t`No program has this in its name.`}</Text>
      ) : null}
      {programs.others ? null : (
        <Text
          px="$1"
          fontSize="$2"
          color="$textMuted"
        >{t`What came without a package manager is not in the list.`}</Text>
      )}
    </YStack>
  );
}

function NothingToShow({ deviceId, programs, obstacle }: ProgramsProps) {
  const setUp = useSetUp(deviceId);
  const wasRead = programs.readAt !== undefined;
  const help = obstacle ? `${obstacle.title}. ${obstacle.help}` : undefined;
  return (
    <EmptyState
      title={wasRead ? t`No package manager found` : t`Not read yet`}
      message={
        wasRead
          ? t`Homebrew, the App Store, winget and apt were looked for.`
          : (help ?? t`The hub asks this computer within 15 minutes.`)
      }
    >
      {obstacle ? null : (
        <XStack gap="$2" flexWrap="wrap" justify="center">
          <ReadButton deviceId={deviceId} label={wasRead ? t`Read again` : t`Read now`} />
          {setUp.map(({ name, words, icon, run }) => (
            <QuietButton key={name} icon={icon} onPress={run}>
              {words}
            </QuietButton>
          ))}
        </XStack>
      )}
    </EmptyState>
  );
}

export function ProgramsScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const query = usePrograms(deviceId);
  const nodes = useNodes();
  useTellMissing(nodes, t`computers`);
  const now = useNow();
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={query}
        loading={t`Loading the programs…`}
        shape={<ProgramsShape />}
        failed={t`Could not load the programs`}
      >
        {(programs) => {
          const obstacle = nodes.data && obstacleAt(deviceId, nodes.data);
          const page = { deviceId, programs, obstacle };
          return (
            <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ grow: 1 }}>
              <PageColumn kind="text" flex={1} pt={pageEdge} pb={spaceBelow} gap="$4">
                <ComputerName deviceId={deviceId} summary={summaryOf(programs, now)} />
                {listsOf(programs).length > 0 ? (
                  <Programs {...page} />
                ) : (
                  <NothingToShow {...page} />
                )}
              </PageColumn>
            </ScrollView>
          );
        }}
      </QueryView>
    </View>
  );
}
