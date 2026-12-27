import type { DevicePackages } from '@tsynapse/api';
import { Copy, RefreshCw } from '@tamagui/lucide-icons';
import { Button, EmptyState, PlatformIcon, SearchField } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, Text, View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import type { Obstacle } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { useDevice } from '../devices-queries';
import { usePrograms, useReadPrograms, useRememberedComputers } from './programs-queries';
import { ProgramList } from './program-list';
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
    <Button
      look="outline"
      icon={RefreshCw}
      busy={reading.isPending}
      onPress={() => reading.mutate()}
    >
      {label}
    </Button>
  );
}

function SetUpButton({ deviceId }: { readonly deviceId: string }) {
  const node = useNodes().data?.find(({ id }) => id === deviceId);
  const { data: remembered = [] } = useRememberedComputers();
  if (!node || sourcesFor(node, remembered).length === 0) return null;
  return (
    <Button
      look="outline"
      icon={Copy}
      onPress={() => router.push({ pathname: '/devices/set-up/[deviceId]', params: { deviceId } })}
    >
      Set up like another computer
    </Button>
  );
}

type ProgramsProps = {
  readonly deviceId: string;
  readonly programs: DevicePackages;
  readonly obstacle: Obstacle | undefined;
};

function Programs({ deviceId, programs, obstacle }: ProgramsProps) {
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
            {`${obstacle.title}, so this is the list that the hub remembers.`}
          </Text>
        ) : (
          <XStack gap="$2" flexWrap="wrap">
            <ReadButton deviceId={deviceId} label="Read again" />
            <SetUpButton deviceId={deviceId} />
          </XStack>
        )}
        {countOf(lists) > searchedFrom ? (
          <XStack>
            <SearchField label="Find a program" value={typed} onChange={setTyped} />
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
        <Text role="status" px="$1" color="$textMuted">
          No program has this in its name.
        </Text>
      ) : null}
      <Text px="$1" fontSize="$2" color="$textMuted">
        {programs.others
          ? 'The hub asks once a week and keeps only the names.'
          : 'The hub asks once a week and keeps only the names. What came without one of these package managers is not in the list.'}
      </Text>
    </YStack>
  );
}

function NothingToShow({ deviceId, programs, obstacle }: ProgramsProps) {
  const wasRead = programs.readAt !== undefined;
  const help = obstacle ? `${obstacle.title}. ${obstacle.help}` : undefined;
  return (
    <EmptyState
      title={wasRead ? 'No package manager found' : 'Not read yet'}
      message={
        wasRead
          ? 'Homebrew, the App Store, winget and apt were looked for.'
          : (help ??
            'The hub asks this computer by itself within 15 minutes, and then once a week.')
      }
    >
      {obstacle ? null : (
        <XStack gap="$2" flexWrap="wrap" justify="center">
          <ReadButton deviceId={deviceId} label={wasRead ? 'Read again' : 'Read now'} />
          <SetUpButton deviceId={deviceId} />
        </XStack>
      )}
    </EmptyState>
  );
}

type ComputerNameProps = { readonly deviceId: string; readonly summary: string | undefined };

function ComputerName({ deviceId, summary }: ComputerNameProps) {
  const query = useDevice(deviceId);
  useTellMissing(query, 'name of the computer');
  const device = query.data;
  return (
    <XStack items="center" gap="$3" minH={44}>
      <PlatformIcon platform={device?.os ?? ''} />
      <YStack flex={1} minW={0}>
        <Text role="heading" fontSize="$5" fontWeight="600" numberOfLines={1}>
          {device?.displayName ?? 'Computer'}
        </Text>
        {summary ? (
          <Text fontSize="$2" color="$textMuted">
            {summary}
          </Text>
        ) : null}
      </YStack>
    </XStack>
  );
}

export function ProgramsScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  const query = usePrograms(deviceId);
  const nodes = useNodes();
  useTellMissing(nodes, 'computers');
  const now = useNow();
  return (
    <View flex={1} bg="$background">
      <QueryView query={query} loading="Loading the programs…" failed="Could not load the programs">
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
