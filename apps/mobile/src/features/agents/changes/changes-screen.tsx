import { t } from '@lingui/core/macro';
import type { AgentSession, AgentTurn } from '@tsynapse/api';
import {
  Button,
  EmptyState,
  endGoesBelow,
  Reveal,
  Swap,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState, type ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';
import { WakeOffer } from '@/features/files/wake-offer';
import { computerNeedsUpdate, hubNeedsUpdate } from '@/hub/needs-update';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { PanelHead } from '@/navigation/side-panel/panel-head';
import { usePanelPlace } from '@/navigation/side-panel/side-panel';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';

import { BottomBar, PageWithBar } from '../bottom-bar';
import { closeBeside } from '../open-agent';
import { useSessionBranch } from '../publish/branch-queries';
import { QueuedMessages } from '../queue/queued-messages';
import { Composer } from '../sessions/composer';
import { useSession } from '../sessions/session-queries';
import { useWaitingMessages } from '../sessions/waiting-queries';
import { useComputers } from '../use-computers';
import { WorktreeGone } from '../worktrees/worktree-details';

import { useFolderChanges, useTurns, whoIsOlder } from './change-queries';
import { type PickedLine } from './comment-form';
import { isSameLine } from './comment-store';
import { mostComments } from './comment-text';
import { RangeBar } from './range-bar';
import { everything, keyOf, turnIn, type Range } from './ranges';
import { useComments } from './use-comments';
import { useLastLook } from './use-last-look';
import { useLookAgainWhenBack } from './use-look-again';
import { EditedComment } from './edited-comment';
import { FileList } from './file-list';

const noTurns: readonly AgentTurn[] = [];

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
