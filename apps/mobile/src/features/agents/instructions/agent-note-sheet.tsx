import { t } from '@lingui/core/macro';
import type { AgentNote } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, Button, confirm, Text } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { showFailure } from '@/hub/show-failure';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { AnswerText } from '../text/answer-text';

import { useAgentNote, useDeleteAgentNote, type ProjectPlace } from './note-queries';

const sheetId = 'agent-note-sheet';

type NoteRequest = { readonly place: ProjectPlace; readonly note: AgentNote };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'agent-note-sheet': SheetDefinition<{ payload: NoteRequest }>;
  }
}

export function openAgentNote(place: ProjectPlace, note: AgentNote) {
  void openSheet(sheetId, { place, note });
}

function NoteText({ place, note }: NoteRequest) {
  const query = useAgentNote(place, note.name);
  const { mutate, isPending } = useDeleteAgentNote(place, note.name);
  const remove = async (version: string) => {
    const isSure = await confirm({
      title: t`Delete this note?`,
      message: t`Later sessions of Claude Code no longer know it. This cannot be undone.`,
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (!isSure) return;
    mutate(version, {
      onSuccess: () => void SheetManager.hide(sheetId),
      onError: (error) => showFailure(t`Not deleted`, error),
    });
  };
  return (
    <QueryView
      query={query}
      loading={t`Reading the note…`}
      failed={t`Could not read the note`}
      fits="content"
    >
      {({ text, version }) => (
        <YStack gap="$4">
          {text === '' ? (
            <Text color="$textMuted">{t`This note is empty.`}</Text>
          ) : (
            <AnswerText what="document">{text}</AnswerText>
          )}
          <XStack>
            <Button
              color="$dangerText"
              icon={Trash2}
              busy={isPending}
              onPress={() => void remove(version)}
            >
              {t`Delete`}
            </Button>
          </XStack>
        </YStack>
      )}
    </QueryView>
  );
}

export function AgentNoteSheet({ payload }: SheetProps<'agent-note-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title={payload ? revealHidden(payload.note.title) : t`Note`}
      subtitle={payload?.note.name}
    >
      {payload ? <NoteText {...payload} /> : null}
    </BottomSheet>
  );
}
