import type { DevicePackages, PackageList } from '@tsynapse/api';
import { Copy, RefreshCw } from '@tamagui/lucide-icons';
import { Button, Card, EmptyState, PlatformIcon, SearchField, Section } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, Text, View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { PlainText } from '@/features/agents/text/plain-text-view';
import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { useDevice } from '../devices-queries';
import { usePrograms, useReadPrograms, useRememberedComputers } from './programs-queries';
import {
  countOf,
  kindOf,
  noProgram,
  notOffered,
  summaryOf,
  titleOf,
  troubleOf,
  withWords,
} from './programs-words';
import { sourcesFor } from './set-up/set-up-plan';

const shownAtFirst = 20;

type ListProps = {
  readonly list: PackageList;
  readonly trouble: string | undefined;
  readonly searched: boolean;
};

function ProgramList({ list, trouble, searched }: ListProps) {
  const [all, setAll] = useState(false);
  const { packages } = list;
  const shown = all || searched ? packages : packages.slice(0, shownAtFirst);
  return (
    <Section label={titleOf(list)}>
      {trouble ? (
        <Text px="$1" fontSize="$2" color="$warningText">
          {trouble}
        </Text>
      ) : null}
      {shown.length > 0 ? (
        <Card py="$2" gap="$1">
          {shown.map((entry) => (
            <XStack key={`${entry.kind}:${entry.name}`} items="center" gap="$3" minH={32}>
              <PlainText flex={1} minW={0} fontSize="$3">
                {entry.name}
              </PlainText>
              <Text fontSize="$2" color="$textMuted">
                {kindOf(entry)}
              </Text>
            </XStack>
          ))}
        </Card>
      ) : null}
      {shown.length < packages.length ? (
        <Button look="outline" self="flex-start" onPress={() => setAll(true)}>
          {`Show all ${packages.length}`}
        </Button>
      ) : null}
    </Section>
  );
}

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
  const found = withWords(programs.items, words);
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
        {countOf(programs.items) > shownAtFirst ? (
          <XStack>
            <SearchField label="Find a program" value={typed} onChange={setTyped} />
          </XStack>
        ) : null}
      </YStack>
      {found.map((list) => (
        <ProgramList
          key={list.manager}
          list={list}
          trouble={troubleOf(list, programs, now)}
          searched={words !== ''}
        />
      ))}
      {words && found.length === 0 ? (
        <Text role="status" px="$1" color="$textMuted">
          No program has this in its name.
        </Text>
      ) : null}
      <Text px="$1" fontSize="$2" color="$textMuted">
        The hub asks once a week and keeps only the names. What came without one of these package
        managers is not in the list.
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
  const { data: device } = useDevice(deviceId);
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
  const node = useNodes().data?.find(({ id }) => id === deviceId);
  const now = useNow();
  return (
    <View flex={1} bg="$background">
      <QueryView query={query} loading="Loading the programs…" failed="Could not load the programs">
        {(programs) => {
          const obstacle = node ? obstacleTo(node, 'terminal', notOffered) : noProgram;
          const page = { deviceId, programs, obstacle };
          return (
            <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ grow: 1 }}>
              <PageColumn kind="text" flex={1} pt={pageEdge} pb={spaceBelow} gap="$4">
                <ComputerName deviceId={deviceId} summary={summaryOf(programs, now)} />
                {programs.items.length > 0 ? <Programs {...page} /> : <NothingToShow {...page} />}
              </PageColumn>
            </ScrollView>
          );
        }}
      </QueryView>
    </View>
  );
}
