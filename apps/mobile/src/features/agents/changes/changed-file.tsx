import type { AgentChangedFile } from '@tsynapse/api';
import { ChevronDown, ChevronRight } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { memo } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { QueryView } from '@/queries/query-view';

import { DiffView, LineCounts, type LinePicking } from '../sessions/steps/diff-view';
import { revealHidden } from '../text/plain-text';

import { useFileChange } from './change-queries';
import type { PickedLine } from './comment-form';
import { isSameLine } from './comment-store';
import { nameAndFolder } from './counts';
import { keyOf, viewOf, type Range } from './ranges';
import { useComments } from './use-comments';

const kinds: Readonly<Record<AgentChangedFile['kind'], string>> = {
  create: 'New',
  change: 'Changed',
  delete: 'Deleted',
  move: 'Moved',
};

const hiddenText: Readonly<Record<NonNullable<AgentChangedFile['hidden']>, string>> = {
  binary: 'This is not text, so there are no lines to compare.',
  large: 'This file is larger than 5 MB, so its lines are not compared.',
};

type FileProps = {
  readonly sessionId: string;
  readonly range: Range;
  readonly isOver: boolean;
  readonly file: AgentChangedFile;
  readonly picked: PickedLine | undefined;
  readonly onPick: (line: PickedLine) => void;
};

function useLinePicking(props: FileProps): LinePicking {
  const { sessionId, range, isOver, file, picked, onPick } = props;
  const { comments } = useComments(sessionId);
  const { path } = file;
  return {
    markOf: ({ place }) => {
      if (!place) return undefined;
      const line = { path, ...place, view: viewOf(range, place.side, isOver) };
      if (picked && isSameLine(picked, line)) return 'picked';
      return comments.some((comment) => isSameLine(comment, line)) ? 'commented' : undefined;
    },
    onPick: ({ place, content }) => {
      if (place) onPick({ path, content, ...place, view: viewOf(range, place.side, isOver) });
    },
  };
}

function FileDiff(props: FileProps) {
  const { sessionId, range, file } = props;
  const query = useFileChange(sessionId, file, range);
  const picking = useLinePicking(props);
  return (
    <QueryView
      query={query}
      fits="content"
      loading="Loading the file…"
      failed="Could not load the file"
    >
      {(change) => (
        <YStack gap="$2">
          <DiffView
            id={`changes/${sessionId}/${keyOf(range)}/${file.path}`}
            change={{ ...change, kind: file.kind }}
            isOnlyOne
            picking={picking}
          />
          {change.diff ? null : (
            <Text fontSize="$2" color="$textMuted">
              {file.kind === 'move' ? 'Its lines are the same.' : 'It has no changed lines.'}
            </Text>
          )}
        </YStack>
      )}
    </QueryView>
  );
}

type ChangedFileProps = FileProps & {
  readonly open: boolean;
  readonly comments: number;
  readonly onToggle: (path: string) => void;
};

function commentsText(count: number): string {
  return `${count} ${count === 1 ? 'comment' : 'comments'}`;
}

export const ChangedFile = memo(function ChangedFile(props: ChangedFileProps) {
  const { open, comments, onToggle, ...file } = props;
  const { kind, path, added, removed, hidden } = file.file;
  const { name, folder } = nameAndFolder(path);
  const Chevron = open ? ChevronDown : ChevronRight;
  const about = [kinds[kind], folder].filter(Boolean).join(' · ');
  return (
    <YStack borderBottomWidth={1} borderColor="$borderColor">
      <Button
        look="ghost"
        height="auto"
        minH={56}
        mx="$-2"
        px="$2"
        py="$2"
        justify="flex-start"
        aria-label={[
          revealHidden(path),
          kinds[kind],
          `${added} added`,
          `${removed} removed`,
          comments > 0 ? commentsText(comments) : '',
        ]
          .filter(Boolean)
          .join(', ')}
        aria-expanded={open}
        onPress={() => onToggle(path)}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <Chevron size={18} color="$textMuted" />
          <YStack flex={1} minW={0} items="flex-start">
            <Text maxW="100%" fontSize="$3" color="$color" numberOfLines={1}>
              {revealHidden(name)}
            </Text>
            <Text maxW="100%" fontSize="$1" color="$textMuted" numberOfLines={1}>
              {revealHidden(about)}
            </Text>
          </YStack>
          {comments > 0 ? (
            <Text fontSize="$1" fontWeight="600" color="$warningText">
              {commentsText(comments)}
            </Text>
          ) : null}
          <LineCounts added={added} removed={removed} />
        </XStack>
      </Button>
      <Reveal open={open}>
        <YStack pb="$3">
          {hidden ? (
            <Text fontSize="$2" color="$textMuted">
              {hiddenText[hidden]}
            </Text>
          ) : (
            <FileDiff {...file} />
          )}
        </YStack>
      </Reveal>
    </YStack>
  );
});
