import { plural, t } from '@lingui/core/macro';
import type {
  AgentChangedFile,
  AgentFolderChanges,
  AgentSession,
  AgentSessionBranch,
  AgentTurn,
} from '@tsynapse/api';
import {
  Button,
  EmptyState,
  endGoesBelow,
  oneLineOrTwo,
  Reveal,
  Swap,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState, type ReactNode } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { columnStyle, PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { PlainText } from '@/components/plain-text-view';
import { useOpened } from '@/components/use-opened';
import { WakeOffer } from '@/features/files/wake-offer';
import { computerNeedsUpdate, hubNeedsUpdate } from '@/hub/needs-update';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { PanelHead } from '@/navigation/side-panel/panel-head';
import { usePanelPlace } from '@/navigation/side-panel/side-panel';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { BottomBar, PageWithBar } from '../bottom-bar';
import { workplaceName } from '../names';
import { closeBeside, returnToSession } from '../open-agent';
import { isAtWork } from '../opinions/answer-opinions';
import { useOpinions } from '../opinions/opinion-queries';
import { OpinionsMade } from '../opinions/opinion-row';
import { ReviewButton } from '../opinions/review-button';
import { isOpinion } from '../overview/arrange-sessions';
import { BranchLine } from '../publish/branch-line';
import { useSessionBranch } from '../publish/branch-queries';
import { PublishButton } from '../publish/publish-button';
import { QueuedMessages } from '../queue/queued-messages';
import { Composer } from '../sessions/composer';
import { useSession } from '../sessions/session-queries';
import { LineCounts } from '../sessions/steps/diff-view';
import { useWaitingMessages } from '../sessions/waiting-queries';
import { TakeBackButton, WhyNotTakenBack } from '../take-back/take-back-button';
import { useComputers } from '../use-computers';
import { WorktreeGone } from '../worktrees/worktree-details';

import { useFolderChanges, useTurns, whoIsOlder } from './change-queries';
import { ChangedFile } from './changed-file';
import { CommentForm, type PickedLine } from './comment-form';
import { isSameLine, type LineComment } from './comment-store';
import { mostComments } from './comment-text';
import { countOfFiles } from './counts';
import { obstacleText } from './obstacles';
import { RangeBar } from './range-bar';
import { aboutRange, leftOutText, nothingIn } from './range-text';
import { everything, keyOf, turnIn, viewOf, type Range } from './ranges';
import { useComments } from './use-comments';
import { useLastLook } from './use-last-look';
import { useLookAgainWhenBack } from './use-look-again';

const noTurns: readonly AgentTurn[] = [];

type SummaryProps = {
  readonly session: AgentSession;
  readonly changes: AgentFolderChanges;
  readonly computer: string;
  readonly range: Range;
  readonly turns: readonly AgentTurn[];
  readonly inWorktree: boolean;
  readonly branch: AgentSessionBranch | undefined;
  readonly awaitsBranch: boolean;
};

function Summary(props: SummaryProps) {
  const { session, changes, computer, range, turns, inWorktree, branch, awaitsBranch } = props;
  const now = useNow();
  const isPanel = usePanelPlace() !== undefined;
  const { added, removed } = changes;
  const place = workplaceName(session);
  const leftOut = leftOutText(changes);
  const opinions = useOpinions(session);
  return (
    <YStack gap="$1" pb="$3">
      <XStack items="center" gap="$2">
        <Text flex={1} minW={0} fontSize="$4" fontWeight="600" numberOfLines={oneLineOrTwo()}>
          {plural(countOfFiles(changes), {
            one: `# file in ${place} on ${computer}`,
            other: `# files in ${place} on ${computer}`,
          })}
        </Text>
        <LineCounts added={added} removed={removed} />
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {aboutRange(range, turns, changes, now)}
      </Text>
      {leftOut ? (
        <Text fontSize="$2" color="$textMuted">
          {leftOut}
        </Text>
      ) : null}
      <XStack mt="$1" gap="$2" flexWrap="wrap">
        {isPanel ? null : (
          <Button look="outline" onPress={() => returnToSession(session.id)}>
            {t`Open the session`}
          </Button>
        )}
        <TakeBackButton {...{ session, computer, turns, inWorktree, range }} />
        <PublishButton session={session} computer={computer} branch={branch} />
        {isOpinion(session) ? null : (
          <ReviewButton sessionId={session.id} offered={!opinions.some(isAtWork)} />
        )}
      </XStack>
      <OpinionsMade made={opinions.filter((made) => made.changes)} judgedId={session.id} />
      <WhyNotTakenBack {...{ session, turns, inWorktree, range }} />
      <BranchLine branch={branch} isAwaited={awaitsBranch} computer={computer} session={session} />
    </YStack>
  );
}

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

function FileList(props: FileListProps) {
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
          <Summary {...props} />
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

type ProblemProps = {
  readonly error: unknown;
  readonly range: Range;
  readonly computer: string;
  readonly away: boolean;
};

function problemText({ error, range, computer, away }: ProblemProps) {
  switch (range.name === 'everything' ? whoIsOlder(error) : undefined) {
    case 'hub':
      return hubNeedsUpdate;
    case 'computer':
      return computerNeedsUpdate(computer);
    case undefined:
      return away
        ? {
            title: t`${computer} is not connected`,
            message: t`The changes are only on that computer. They show up when it is back.`,
          }
        : undefined;
  }
}

function Head({ sessionId }: { readonly sessionId: string }) {
  if (!usePanelPlace()) return <PageTitle>{t`Changes`}</PageTitle>;
  return (
    <PanelHead
      title={t`Changes`}
      what={t`the changes`}
      back={t`Back to the agent`}
      onClose={() => closeBeside(sessionId)}
    />
  );
}

type LineBarProps = { readonly open: boolean; readonly children: ReactNode };

function LineBar({ open, children }: LineBarProps) {
  return (
    <Reveal open={open} follows keeps="bottom">
      <View bg="$surface" borderTopWidth="$line.hairline" borderColor="$borderColor">
        <PageColumn kind="text" py="$3">
          {children}
        </PageColumn>
      </View>
    </Reveal>
  );
}

function LoadedChanges({ session }: { readonly session: AgentSession }) {
  const computers = useComputers();
  const computer = computers.get(session.nodeId);
  const name = computers.nameOf(session.nodeId);
  const [range, setRange] = useState(everything);
  const query = useFolderChanges(session, range);
  const known = useTurns(session);
  useTellMissing(known, t`changes of each turn`);
  const branch = useSessionBranch(session);
  const turns = known.data?.items ?? noTurns;
  const lastLook = useLastLook(session.id, known.data);
  const { comments, put, remove } = useComments(session.id);
  const [picked, setPicked] = useState<PickedLine>();
  const [editing, setEditing] = useState(0);
  const isBeside = usePanelPlace() === 'beside';
  const away = computer?.connected === false;
  const expectsBranch = Boolean(query.data) && !away && !whoIsOlder(branch.error);
  useTellMissing(branch, t`branch`, expectsBranch);
  const problem = query.data
    ? undefined
    : problemText({ error: query.error, range, computer: name, away });
  useLookAgainWhenBack(away, query);
  const close = () => setPicked(undefined);
  const before = picked && comments.find((comment) => isSameLine(comment, picked));
  const isFull = comments.length >= mostComments && !before;

  const choose = (chosen: Range) => {
    setRange(chosen);
    setPicked(undefined);
  };

  const pick = (line: PickedLine) => {
    setPicked(line);
    setEditing((count) => count + 1);
  };

  const comment =
    picked && isFull ? (
      <XStack {...endGoesBelow} items="center" columnGap="$2">
        <Text {...textBeforeAnEnd()} fontSize="$2" color="$textMuted">
          {t`${mostComments} comments are the most for one message. Send them first.`}
        </Text>
        <Button look="outline" onPress={close}>
          {t`Close`}
        </Button>
      </XStack>
    ) : picked ? (
      <EditedComment
        key={editing}
        sessionId={session.id}
        range={range}
        isOver={turnIn(range, turns)?.endedAt !== undefined}
        file={query.data?.files.find(({ path }) => path === picked.path)}
        picked={picked}
        onMove={setPicked}
        onClose={close}
        comments={{ comments, put, remove }}
      />
    ) : null;

  return (
    <PageWithBar head={<Head sessionId={session.id} />}>
      <RangeBar
        computer={name}
        turns={turns}
        isLoading={known.isLoading}
        problem={query.data && !known.data ? known.error : undefined}
        range={range}
        lastLook={lastLook}
        onChoose={choose}
      />
      {problem ? (
        <View flex={1} items="center" pb={spaceBelow}>
          <EmptyState {...problem} />
          <WakeOffer computer={computer} inGap="$4" then={t`Then the changes show up here.`} />
        </View>
      ) : (
        <QueryView
          query={query}
          loading={t`Comparing the folder…`}
          failed={t`Could not load the changes`}
        >
          {(changes) => (
            <FileList
              key={keyOf(range)}
              session={session}
              changes={changes}
              computer={name}
              range={range}
              turns={turns}
              inWorktree={known.data?.apart === true}
              branch={branch.data}
              awaitsBranch={branch.isLoading && !changes.obstacle}
              refetch={() => Promise.all([query.refetch(), branch.refetch()])}
              picked={picked}
              onPick={pick}
            />
          )}
        </QueryView>
      )}
      {isBeside ? (
        <LineBar open={comment !== null}>{comment}</LineBar>
      ) : (
        <BottomBar
          above={
            <Reveal open={!picked && !session.worktree?.removed} inGap="$2">
              <YStack gap="$2">
                <QueuedMessages session={session} computer={name} away={away} />
              </YStack>
            </Reveal>
          }
        >
          <Swap at={picked ? `line ${editing}` : 'message'}>
            <YStack gap="$2">
              {comment ??
                (session.worktree?.removed ? (
                  <WorktreeGone session={session} />
                ) : (
                  <Composer session={session} computer={name} />
                ))}
            </YStack>
          </Swap>
        </BottomBar>
      )}
    </PageWithBar>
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
  useWaitingMessages(sessionId);
  return (
    <View key={sessionId} flex={1} bg="$background">
      <QueryView
        query={useSession(sessionId)}
        loading={t`Loading the session…`}
        failed={t`Could not load the session`}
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
