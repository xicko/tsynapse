import { t } from '@lingui/core/macro';
import type { AgentChangedFile } from '@tsynapse/api';
import { ArrowDown, ArrowUp } from '@tamagui/lucide-icons';
import { Button, IconButton, scale, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform } from 'react-native';
import { XStack, YStack } from 'tamagui';

import { DeleteButton } from '@/components/delete-button';
import { PlainText } from '@/components/plain-text-view';

import { MultilineField } from '../multiline-field';
import { isSamePlace, numberedLines } from '../sessions/steps/numbered-lines';

import { useFileChange } from './change-queries';
import type { LineComment } from './comment-store';
import { noteLimit, placeOf } from './comment-text';
import { nameAndFolder } from './counts';
import { viewOf, type Range } from './ranges';

export type PickedLine = Omit<LineComment, 'note'>;

type CommentFormProps = {
  readonly sessionId: string;
  readonly range: Range;
  readonly isOver: boolean;
  readonly file: AgentChangedFile | undefined;
  readonly picked: PickedLine;
  readonly before: LineComment | undefined;
  readonly onMove: (line: PickedLine) => void;
  readonly onSave: (comment: LineComment, instead: LineComment | undefined) => void;
  readonly onRemove: (comment: LineComment) => void;
  readonly onClose: () => void;
};

type MovesProps = Pick<CommentFormProps, 'sessionId' | 'range' | 'isOver' | 'picked' | 'onMove'> & {
  readonly file: AgentChangedFile;
};

function Moves({ sessionId, range, isOver, file, picked, onMove }: MovesProps) {
  const { data } = useFileChange(sessionId, file, range);
  const lines = numberedLines(data?.diff ?? '').flatMap(({ place, content }) =>
    place
      ? [{ ...place, path: picked.path, content, view: viewOf(range, place.side, isOver) }]
      : [],
  );
  const at = lines.findIndex((line) => isSamePlace(line, picked));
  const above = at > 0 ? lines[at - 1] : undefined;
  const below = at >= 0 ? lines[at + 1] : undefined;
  return (
    <>
      <IconButton
        label={t`Choose the line above`}
        icon={ArrowUp}

        disabled={!above}
        onPress={() => above && onMove(above)}
        look="secondary"
      />
      <IconButton
        label={t`Choose the line below`}
        icon={ArrowDown}

        disabled={!below}
        onPress={() => below && onMove(below)}
        look="secondary"
      />
    </>
  );
}

export function CommentForm(props: CommentFormProps) {
  const { sessionId, range, isOver, file, picked, before } = props;
  const { onMove, onSave, onRemove, onClose } = props;
  const [note, setNote] = useState(before?.note ?? '');
  const isBlank = note.trim() === '';
  const save = () => {
    if (!isBlank) onSave({ ...picked, note: note.trim() }, before);
  };
  return (
    <YStack gap="$2">
      <XStack items="center" gap="$2">
        <YStack flex={1} minW={0}>
          <Text fontSize="$3" fontWeight="600" numberOfLines={1}>
            {`${nameAndFolder(picked.path).name}, ${placeOf(picked)}`}
          </Text>
          <PlainText code fontSize="$1" color="$textMuted" numberOfLines={1}>
            {picked.content.trim() || t`An empty line`}
          </PlainText>
        </YStack>
        {file ? (
          <Moves
            sessionId={sessionId}
            range={range}
            isOver={isOver}
            file={file}
            picked={picked}
            onMove={onMove}
          />
        ) : null}
      </XStack>
      <MultilineField
        label={t`Comment on this line`}
        labelShown={false}
        placeholder={t`Comment on this line`}
        value={note}
        onChangeText={setNote}
        onSubmit={save}
        maxLength={noteLimit}
        autoFocus={Platform.OS === 'web'}
        minH={scale.size.true}
        mostLines={6}
      />
      <XStack gap="$2" flexWrap="wrap" justify="flex-end">
        {before ? (
          <DeleteButton marginInlineEnd="auto" onPress={() => onRemove(before)}>
            {t`Remove`}
          </DeleteButton>
        ) : null}
        <Button look="outline" onPress={onClose}>{t`Cancel`}</Button>
        <Button look="primary" disabled={isBlank} onPress={save}>
          {before ? t`Save` : t`Add the comment`}
        </Button>
      </XStack>
    </YStack>
  );
}
