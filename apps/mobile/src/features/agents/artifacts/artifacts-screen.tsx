import { t } from '@lingui/core/macro';
import { Filter } from '@tamagui/lucide-icons';
import { ChoiceGroup, IconButton, Reveal, SearchField } from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { revealHidden } from '@/components/plain-text';
import { useTabInAddress } from '@/components/tab-in-address';
import { useSettled } from '@/components/use-settled';
import { useNodes } from '@/features/nodes/nodes-queries';
import { isMissing } from '@/hub/is-missing';
import { openSheet } from '@/sheets/open-sheet';

import { openSession } from '../open-agent';

import { kindChoices, lists, type ArtifactFilter, type ListName } from './artifact-choice';
import { useLibrary, useToReview } from './artifact-queries';
import { ArtifactRows } from './artifact-rows';

const names = ['review', 'all', 'starred'] as const;

const nothing = {
  review: {
    title: t`Nothing to review`,
    message: t`Pages, documents, pictures and files from your agents are here until you open them.`,
  },
  all: {
    title: t`Nothing yet`,
    message: t`Pages, documents, pictures and files from your agents are here.`,
  },
  starred: {
    title: t`Nothing has a star`,
    message: t`Give a star to what you want to keep. Without one it is deleted with the output of its session.`,
  },
} as const;

const nothingFound = {
  title: t`Nothing found`,
  message: t`Nothing here fits the search and the filter.`,
  isPlain: true,
};

type NarrowProps = {
  readonly typed: string;
  readonly filter: ArtifactFilter;
  readonly onType: (text: string) => void;
  readonly onFilter: (filter: ArtifactFilter) => void;
};

function Narrow({ typed, filter, onType, onFilter }: NarrowProps) {
  const { kind, project } = filter;
  const chooseFilter = async () => {
    const chosen = await openSheet('artifact-filter-sheet', { filter });
    if (chosen) onFilter(chosen);
  };
  return (
    <YStack>
      <XStack gap="$2">
        <SearchField label={t`Search by title`} value={typed} onChange={onType} />
        <IconButton
          label={t`Filter`}
          icon={Filter}
          look="secondary"
          onPress={() => void chooseFilter()}
        />
      </XStack>
      <Reveal open={kind !== undefined || project !== undefined}>
        <XStack gap="$2" pt="$2" flexWrap="wrap">
          {kind ? (
            <Chip
              label={kindChoices.find(({ value }) => value === kind)?.label ?? kind}
              onRemove={() => onFilter({ project })}
            />
          ) : null}
          {project ? (
            <Chip label={revealHidden(project.name)} onRemove={() => onFilter({ kind })} />
          ) : null}
        </XStack>
      </Reveal>
    </YStack>
  );
}

export function ArtifactsScreen() {
  const [list, setList] = useTabInAddress<ListName>(names, undefined, 'list');
  const [typed, setTyped] = useState('');
  const [filter, setFilter] = useState<ArtifactFilter>({});
  const search = useSettled(typed.trim());
  const isLibrary = list !== 'review';
  const choice = {
    show: isLibrary ? list : 'all',
    search,
    kind: filter.kind,
    projectId: filter.project?.id,
  } as const;
  const toReview = useToReview();
  const library = useLibrary(choice, isLibrary);
  const { data: nodes } = useNodes();
  const isBare = !isLibrary && toReview.data?.length === 0 && nodes?.length === 0;
  const isNarrow = isLibrary && Boolean(search || filter.kind || filter.project);
  if (isMissing(toReview.error)) return <NeedsUpdate />;
  return (
    <ArtifactRows
      query={isLibrary ? library : toReview}
      listId={isLibrary ? JSON.stringify(choice) : list}
      header={
        <YStack gap="$3" pb="$3">
          <Reveal open={!isBare} inGap="$3">
            <ChoiceGroup
              label={t`What to show`}
              labelShown={false}
              choices={lists}
              selected={list}
              onSelect={setList}
            />
          </Reveal>
          <Reveal open={isLibrary} inGap="$3">
            <Narrow typed={typed} filter={filter} onType={setTyped} onFilter={setFilter} />
          </Reveal>
        </YStack>
      }
      loading={isLibrary ? t`Loading what your agents made…` : t`Loading what is to review…`}
      failed={
        isLibrary ? t`Could not load what your agents made` : t`Could not load what is to review`
      }
      empty={isNarrow ? nothingFound : nothing[list]}
      toReview={isLibrary ? 0 : (toReview.data?.length ?? 0)}
      isMarked={isLibrary}
      onShowInChat={({ sessionId, sequence }) => openSession(sessionId, sequence)}
    />
  );
}
