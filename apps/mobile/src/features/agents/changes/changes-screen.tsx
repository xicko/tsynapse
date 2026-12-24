import type { AgentChangedFile, AgentFolderChanges, AgentSession } from '@tsynapse/api';
import { Button, EmptyState, Swap } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { WakeOffer } from '@/features/files/wake-offer';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { BottomBar } from '../bottom-bar';
import { folderName } from '../names';
import { returnToSession } from '../open-agent';
import { Composer } from '../sessions/composer';
import { useSession } from '../sessions/session-queries';
import { LineCounts, type LinePicking } from '../sessions/steps/diff-view';
import { PlainText } from '../text/plain-text-view';
import { useComputers } from '../use-computers';
import { WorktreeGone } from '../worktrees/worktree-details';

import { useFolderChanges, whoIsOlder } from './change-queries';
import { ChangedFile } from './changed-file';
import { CommentForm, type PickedLine } from './comment-form';
import { isSameLine } from './comment-store';
import { mostComments } from './comment-text';
import { countOfFiles, filesText } from './counts';
import { obstacleText } from './obstacles';
import { useComments } from './use-comments';

const none: ReadonlySet<string> = new Set();

type SummaryProps = {
  readonly session: AgentSession;
  readonly changes: AgentFolderChanges;
  readonly computer: string;
};

function Summary({ session, changes, computer }: SummaryProps) {
  const now = useNow();
  const { added, removed, since } = changes;
  return (
    <YStack gap="$1" pb="$3">
      <XStack items="center" gap="$2">
        <Text flex={1} minW={0} fontSize="$4" fontWeight="600" numberOfLines={1}>
          {`${filesText(countOfFiles(changes))} in ${folderName(session.directory)} on ${computer}`}
        </Text>
        <LineCounts added={added} removed={removed} />
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {`Everything that is different since ${since ? fullTime(since, now) : 'the start'}, also what you or another program changed there. Press a line to comment on it.`}
      </Text>
      <Button self="flex-start" mt="$1" onPress={() => returnToSession(session.id)}>
        Open the session
      </Button>
    </YStack>
  );
}

function LeftOut({ nested, unlisted }: AgentFolderChanges) {
  return (
    <YStack gap="$2" pt="$3">
      {unlisted > 0 ? (
        <Text fontSize="$2" color="$textMuted">
          {`${filesText(unlisted)} more changed, which are not listed here.`}
        </Text>
      ) : null}
      {nested.length > 0 ? (
        <PlainText fontSize="$2" color="$textMuted">
          {`Not compared, because they have a repository of their own: ${nested.join(', ')}`}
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

function FileList({ session, changes, computer, refetch, picked, onPick }: FileListProps) {
  const { refreshing, refresh } = useManualRefresh(refetch);
  const { comments } = useComments(session.id);
  const [open, setOpen] = useState(none);
  const toggle = (path: string) =>
    setOpen((before) => {
      const next = new Set(before);
      if (!next.delete(path)) next.add(path);
      return next;
    });

  const pickingIn = (path: string): LinePicking => ({
    markOf: ({ place }) => {
      if (!place) return undefined;
      const line = { path, ...place };
      if (picked && isSameLine({ ...picked, note: '' }, line)) return 'picked';
      return comments.some((comment) => isSameLine(comment, line)) ? 'commented' : undefined;
    },
    onPick: ({ place, content }) => {
      if (place) onPick({ path, content, ...place });
    },
  });

  const nothing = changes.obstacle
    ? obstacleText(changes.obstacle)
    : { title: 'Nothing is different', message: 'The folder is as it was when the session began.' };
  const isEmpty = countOfFiles(changes) === 0;

  return (
    <FlatList
      testID="changed-files"
      data={changes.files}
      extraData={[open, picked, comments]}
      keyExtractor={fileKey}
      renderItem={({ item }) => (
        <ChangedFile
          sessionId={session.id}
          file={item}
          open={open.has(item.path)}
          comments={comments.filter(({ path }) => path === item.path).length}
          picking={pickingIn(item.path)}
          onToggle={() => toggle(item.path)}
        />
      )}
      keyboardShouldPersistTaps="handled"
      contentContainerStyle={{
        ...columnStyle('text'),
        flexGrow: 1,
        paddingTop: pageEdge,
        paddingBottom: spaceBelow,
      }}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
      ListHeaderComponent={
        isEmpty ? undefined : <Summary session={session} changes={changes} computer={computer} />
      }
      ListEmptyComponent={isEmpty ? <EmptyState {...nothing} /> : undefined}
      ListFooterComponent={<LeftOut {...changes} />}
    />
  );
}

type ProblemProps = { readonly error: unknown; readonly computer: string; readonly away: boolean };

function problemText({ error, computer, away }: ProblemProps) {
  switch (whoIsOlder(error)) {
    case 'hub':
      return {
        title: 'The hub is older than this app',
        message: 'It cannot show changes yet. Update it.',
      };
    case 'computer':
      return {
        title: `${computer} runs an older version of tsyn`,
        message: 'It cannot show changes yet. Update it, and the next session has them.',
      };
    case undefined:
      return away
        ? {
            title: `${computer} is not connected`,
            message: 'The changes are only on that computer. They show up when it is back.',
          }
        : undefined;
  }
}

function LoadedChanges({ session }: { readonly session: AgentSession }) {
  const computers = useComputers();
  const computer = computers.get(session.nodeId);
  const name = computers.nameOf(session.nodeId);
  const query = useFolderChanges(session);
  const { comments, put, remove } = useComments(session.id);
  const [picked, setPicked] = useState<PickedLine>();
  const [editing, setEditing] = useState(0);
  const away = computer?.connected === false;
  const problem = query.data
    ? undefined
    : problemText({ error: query.error, computer: name, away });
  const close = () => setPicked(undefined);
  const before = picked && comments.find((comment) => isSameLine(comment, picked));
  const isFull = comments.length >= mostComments && !before;

  const pick = (line: PickedLine) => {
    setPicked(line);
    setEditing((count) => count + 1);
  };

  return (
    <KeyboardFrame>
      <PageTitle>Changes</PageTitle>
      {problem ? (
        <View flex={1} items="center" pb={spaceBelow}>
          <EmptyState {...problem} />
          <WakeOffer computer={computer} inGap="$4" />
        </View>
      ) : (
        <QueryView
          query={query}
          loading="Comparing the folder…"
          failed="Could not load the changes"
        >
          {(changes) => (
            <FileList
              session={session}
              changes={changes}
              computer={name}
              refetch={query.refetch}
              picked={picked}
              onPick={pick}
            />
          )}
        </QueryView>
      )}
      <BottomBar>
        <Swap at={picked ? `line ${editing}` : 'message'}>
          <YStack gap="$2">
            {picked && isFull ? (
              <XStack items="center" gap="$2">
                <Text flex={1} fontSize="$2" color="$textMuted">
                  {`${mostComments} comments are the most for one message. Send them first.`}
                </Text>
                <Button onPress={close}>Close</Button>
              </XStack>
            ) : picked ? (
              <EditedComment
                key={editing}
                sessionId={session.id}
                file={query.data?.files.find(({ path }) => path === picked.path)}
                picked={picked}
                onMove={setPicked}
                onClose={close}
                comments={{ comments, put, remove }}
              />
            ) : session.worktree?.removed ? (
              <WorktreeGone session={session} />
            ) : (
              <Composer session={session} computer={name} />
            )}
          </YStack>
        </Swap>
      </BottomBar>
    </KeyboardFrame>
  );
}

type EditedCommentProps = Omit<
  Parameters<typeof CommentForm>[0],
  'before' | 'onSave' | 'onRemove'
> & {
  readonly comments: Pick<ReturnType<typeof useComments>, 'comments' | 'put' | 'remove'>;
};

function EditedComment({ comments, ...form }: EditedCommentProps) {
  const { picked, onClose } = form;
  const [before] = useState(() => comments.comments.find((known) => isSameLine(known, picked)));
  return (
    <CommentForm
      {...form}
      before={before}
      onSave={(comment, instead) => {
        comments.put(comment, instead);
        onClose();
      }}
      onRemove={(comment) => {
        comments.remove(comment);
        onClose();
      }}
    />
  );
}

export function ChangesPage({ sessionId }: { readonly sessionId: string }) {
  return (
    <View key={sessionId} flex={1} bg="$background">
      <QueryView
        query={useSession(sessionId)}
        loading="Loading the session…"
        failed="Could not load the session"
      >
        {(session) => <LoadedChanges session={session} />}
      </QueryView>
    </View>
  );
}

export function ChangesScreen() {
  const { sessionId } = useLocalSearchParams<{ sessionId: string }>();
  return (
    <BesideList list="/agents" itemId={sessionId} as="changes">
      <ChangesPage sessionId={sessionId} />
    </BesideList>
  );
}
