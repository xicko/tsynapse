import { plural, t } from '@lingui/core/macro';
import type { AgentChangedFile, AgentFolderChanges } from '@tsynapse/api';
import { EmptyState, Text } from '@tsynapse/ui';
import { FlatList, RefreshControl } from 'react-native';
import { YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { PlainText } from '@/components/plain-text-view';
import { useOpened } from '@/components/use-opened';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { BranchLine } from '../publish/branch-line';
import { TakeBackButton } from '../take-back/take-back-button';

import { ChangedFile } from './changed-file';
import { type PickedLine } from './comment-form';
import { type LineComment } from './comment-store';
import { countOfFiles } from './counts';
import { obstacleText } from './obstacles';
import { nothingIn } from './range-text';
import { turnIn, viewOf } from './ranges';
import { useComments } from './use-comments';
import { ChangesSummary, type SummaryProps } from './changes-summary';

function LeftOut({ nested, unlisted }: AgentFolderChanges) {
  return (
    <YStack gap="$2" pt="$3">
      {unlisted > 0 ? (
        <Text fontSize="$2" color="$textMuted">
          {plural(unlisted, {
            one: '# file more changed, which is not listed here.',
            other: '# files more changed, which are not listed here.',
          })}
        </Text>
      ) : null}
      {nested.length > 0 ? (
        <PlainText fontSize="$2" color="$textMuted">
          {t`Not compared, because they have a repository of their own: ${nested.join(', ')}`}
        </PlainText>
      ) : null}
    </YStack>
  );
}

type FileListProps = SummaryProps & {
  readonly refetch: () => Promise<unknown>;
  readonly picked: PickedLine | undefined;
  readonly onPick: (line: PickedLine) => void;
};

const fileKey = ({ path }: AgentChangedFile) => path;

export function FileList(props: FileListProps) {
  const { session, changes, computer, range, turns, inWorktree, branch, awaitsBranch } = props;
  const { refetch, picked, onPick } = props;
  const { refreshing, refresh } = useManualRefresh(refetch);
  const { comments } = useComments(session.id);
  const { opened, toggle } = useOpened<string>();

  const nothing = changes.obstacle ? obstacleText(changes.obstacle) : nothingIn(range, changes);
  const isOver = turnIn(range, turns)?.endedAt !== undefined;
  const isSeenHere = ({ side, view }: LineComment) => view === viewOf(range, side, isOver);
  const isEmpty = countOfFiles(changes) === 0;

  return (
    <FlatList
      testID="changed-files"
      data={changes.files}
      extraData={[opened, picked, comments]}
      keyExtractor={fileKey}
      renderItem={({ item }) => (
        <ChangedFile
          sessionId={session.id}
          range={range}
          isOver={isOver}
          file={item}
          open={opened.has(item.path)}
          comments={
            comments.filter((comment) => comment.path === item.path && isSeenHere(comment)).length
          }
          picked={picked?.path === item.path ? picked : undefined}
          onPick={onPick}
          onToggle={toggle}
        />
      )}
      initialNumToRender={12}
      windowSize={11}
      keyboardShouldPersistTaps="handled"
      contentContainerStyle={{
        ...columnStyle('text'),
        flexGrow: 1,
        paddingTop: pageEdge,
        paddingBottom: spaceBelow,
      }}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
      ListHeaderComponent={
        isEmpty ? (
          <BranchLine
            branch={branch}
            isAwaited={awaitsBranch}
            computer={computer}
            session={session}
          />
        ) : (
          <ChangesSummary {...props} />
        )
      }
      ListEmptyComponent={
        isEmpty ? (
          <EmptyState {...nothing}>
            <TakeBackButton {...{ session, computer, turns, inWorktree, range }} />
          </EmptyState>
        ) : undefined
      }
      ListFooterComponent={<LeftOut {...changes} />}
    />
  );
}
