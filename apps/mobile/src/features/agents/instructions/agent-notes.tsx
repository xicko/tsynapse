import { t } from '@lingui/core/macro';
import type { AgentNoteList } from '@tsynapse/api';
import { Group, Row, Section, Text } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { useState } from 'react';

import { NeedsUpdate } from '@/components/needs-update';
import { revealHidden } from '@/components/plain-text';
import { QueryView } from '@/queries/query-view';

import { whoIsOlder } from '../changes/change-queries';

import { openAgentNote } from './agent-note-sheet';
import { useAgentNotes, type ProjectPlace } from './note-queries';

const atFirst = 5;

type ListedProps = { readonly place: ProjectPlace; readonly list: AgentNoteList };

function Listed({ place, list }: ListedProps) {
  const [all, setAll] = useState(false);
  const { items, complete } = list;
  if (items.length === 0) {
    return (
      <Text px="$1" color="$textMuted">
        {t`Claude Code has noted nothing about this project.`}
      </Text>
    );
  }
  const shown = all ? items : items.slice(0, atFirst);
  const left = items.length - shown.length;
  return (
    <>
      <Group>
        {shown.map((note) => (
          <Row
            key={note.name}
            title={revealHidden(note.title)}
            icon="ownNotes"
            {...(note.about ? { detail: revealHidden(note.about), detailLines: 2 } : {})}
            onPress={() => openAgentNote(place, note)}
          />
        ))}
      </Group>
      {left > 0 ? <ShowMore more={left} onPress={() => setAll(true)} /> : null}
      {all && !complete ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {t`There are more notes on the computer. These are the newest.`}
        </Text>
      ) : null}
    </>
  );
}

type AgentNotesProps = { readonly place: ProjectPlace; readonly computer: string };

export function AgentNotes({ place, computer }: AgentNotesProps) {
  const query = useAgentNotes(place);
  const older = whoIsOlder(query.error);
  return (
    <Section label={t`Notes of Claude Code`}>
      {older ? (
        <NeedsUpdate computer={older === 'hub' ? undefined : computer} />
      ) : (
        <QueryView
          query={query}
          loading={t`Reading the notes…`}
          shape={<SkeletonGroup detail={2} />}
          failed={t`Could not read the notes`}
          fits="content"
        >
          {(list) => <Listed place={place} list={list} />}
        </QueryView>
      )}
    </Section>
  );
}
