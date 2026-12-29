import { t } from '@lingui/core/macro';
import type { AgentInstructionFile, AgentInstructionList, Node } from '@tsynapse/api';
import { EmptyState, Section, Text } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { RefreshControl, ScrollView } from 'react-native';
import { YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { NeedsUpdate } from '@/components/needs-update';
import { columnStyle, spaceBelow } from '@/components/page-column';
import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { whoIsOlder } from '../changes/change-queries';
import { PageOfComputer } from '../computers/page-of-computer';
import { agentKeys } from '../keys';
import { folderName } from '../names';

import { AgentNotes } from './agent-notes';
import { InstructionCard } from './instruction-card';
import { useInstructions, type InstructionsPlace } from './instruction-queries';
import { openInstructions } from './instructions-sheet';
import { InstructionsPageShape, InstructionsShape } from './instructions-shape';

type FilesProps = {
  readonly label: string;
  readonly place: InstructionsPlace;
  readonly files: readonly AgentInstructionFile[];
};

function Files({ label, place, files }: FilesProps) {
  if (files.length === 0) return null;
  const firstAt = (path: string) => files.find((file) => file.version && file.path === path);
  return (
    <Section label={label}>
      <YStack gap="$3">
        {files.map((file) => {
          const first = file.version ? firstAt(file.path) : undefined;
          return (
            <InstructionCard
              key={file.name}
              file={file}
              sameAs={first === file ? undefined : first?.name}
              onEdit={() => openInstructions(place, file)}
            />
          );
        })}
      </YStack>
    </Section>
  );
}

type LoadedProps = {
  readonly computer: string;
  readonly place: InstructionsPlace;
  readonly list: AgentInstructionList;
  readonly refetch: () => Promise<unknown>;
};

function Loaded({ computer, place, list, refetch }: LoadedProps) {
  const { queryClient } = useHub();
  const { refreshing, refresh } = useManualRefresh(() =>
    Promise.all([
      refetch(),
      queryClient.invalidateQueries({ queryKey: agentKeys.notesOn(place.nodeId) }),
    ]),
  );
  const inFolder = list.items.filter(({ personal }) => !personal);
  const personal = list.items.filter((file) => file.personal);
  if (list.items.length === 0) {
    return (
      <EmptyState
        title={t`No instructions on ${computer}`}
        message={t`Claude Code or Codex has to run there once.`}
      />
    );
  }
  return (
    <ScrollView
      contentContainerStyle={{ ...columnStyle('text'), paddingBottom: spaceBelow }}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
    >
      <YStack gap="$5">
        <Text px="$1" fontSize="$2" color="$textMuted">
          {t`Claude Code reads CLAUDE.md and Codex reads AGENTS.md when they start.`}
        </Text>
        <Files
          label={t`In the folder ${folderName(place.directory ?? '')}`}
          place={place}
          files={inFolder}
        />
        {place.directory ? (
          <AgentNotes
            place={{ nodeId: place.nodeId, directory: place.directory }}
            computer={computer}
          />
        ) : null}
        <Files label={t`In every folder on ${computer}`} place={place} files={personal} />
      </YStack>
    </ScrollView>
  );
}

type OfComputerProps = { readonly node: Node; readonly directory: string | undefined };

function InstructionsOfComputer({ node, directory }: OfComputerProps) {
  useKeepInAddress({ folder: directory });
  const place = { nodeId: node.id, directory };
  const query = useInstructions(place);
  const older = whoIsOlder(query.error);
  if (older) {
    return <NeedsUpdate computer={older === 'hub' ? undefined : node.displayName} />;
  }
  return (
    <QueryView
      query={query}
      loading={t`Reading the instructions…`}
      shape={<InstructionsShape />}
      failed={t`Could not read the instructions`}
    >
      {(list) => (
        <Loaded computer={node.displayName} place={place} list={list} refetch={query.refetch} />
      )}
    </QueryView>
  );
}

export function InstructionsScreen() {
  const address = useLocalSearchParams();
  const [asked] = useState({
    computer: textIn(address, 'computer'),
    folder: textIn(address, 'folder'),
  });
  return (
    <PageOfComputer
      shape={<InstructionsPageShape />}
      words={{
        none: t`What Claude Code and Codex always read on your computers appears here.`,
        away: t`Its instructions appear here when it is on again.`,
        then: t`Then its instructions show up here.`,
      }}
    >
      {(node) => (
        <InstructionsOfComputer
          node={node}
          directory={node.id === asked.computer ? asked.folder : undefined}
        />
      )}
    </PageOfComputer>
  );
}
