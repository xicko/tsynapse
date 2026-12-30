import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { useLocalSearchParams } from 'expo-router';
import type { ReactNode } from 'react';
import { View } from 'tamagui';

import { Notice } from '@/components/notice';
import { givesWay } from '@/components/giving-way';
import { revealHidden } from '@/components/plain-text';
import { WakeOffer } from '@/features/files/wake-offer';
import { PlannedPrompts } from '@/features/later/planned-prompts';
import { PhoneOfSession } from '@/features/test-phones/phone-in-use';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { useAddressHere } from '@/navigation/details/side';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { sequenceOf } from '../agent-routes';
import { useKeptAnswers, useWaitingApprovals } from '../approvals/approval-queries';
import { isOfWorkerIn } from '../approvals/new-requests';
import { WaitingCard } from '../approvals/waiting-card';
import { ChatAndArtifacts } from '../artifacts/chat-and-artifacts';
import { AttachArea } from '../attachments/attach-area';
import { AboveBar, FieldBar, PageWithBar } from '../bottom-bar';
import { NextMessageArea } from '../next-message/next-message-area';
import { EverythingAllowed } from '../everything/everything-allowed';
import { PagesOf } from '../pages/pages-of';
import { ProjectLine } from '../projects/project-line';
import { SessionGoal } from '../goal/session-goal';
import { SharedTask } from '../hand-over/session-hand-over';
import { PausedHere } from '../load/paused-here';
import { hasEnded } from '../overview/arrange-sessions';
import { QueuedMessages } from '../queue/queued-messages';
import { addressWith } from '../sides/shown-sides';
import { RunningSites } from '../sites/running-sites';
import { SuggestionArea } from '../suggestions/suggestion-area';
import { SessionLoops } from '../loops/session-loops';
import { RoomToRead, roomToRead, useTellHeight } from '../room/room-to-read';
import { SessionTasks } from '../tasks/session-tasks';
import { QuoteInto } from '../text/quote/quote-into';
import { useComputers } from '../use-computers';
import { useStandstill } from '../use-standstill';
import { WorktreeGone } from '../worktrees/worktree-details';

import { AskAgain } from './ask-again';
import { Composer } from './composer';
import { LaterMessages } from './later-messages';
import { RestsUnseen } from './rests-unseen';
import { sessionDraft } from './session-draft';
import { useIsHeadRoomy } from './session-head';
import { useSession } from './session-queries';
import { SessionSummary } from './session-summary';
import { SessionTimeline } from './session-timeline';
import { WaitingMessages } from './waiting-messages';
import { useWaitingMessages } from './waiting-queries';

function Conversation({ children }: { readonly children: ReactNode }) {
  const tellHeight = useTellHeight();
  return (
    <View
      grow={1}
      shrink={givesWay.late}
      flexBasis={roomToRead()}
      minH={0}
      testID="conversation"
      onLayout={({ nativeEvent }) => tellHeight?.(nativeEvent.layout.height)}
    >
      {children}
    </View>
  );
}

type LoadedSessionProps = { readonly session: AgentSession; readonly from: number | undefined };

function LoadedSession({ session, from }: LoadedSessionProps) {
  const computers = useComputers();
  const isRoomy = useIsHeadRoomy();
  const name = computers.nameOf(session.nodeId);
  const computer = computers.get(session.nodeId);
  const isOff = computer?.connected === false;
  const away = isOff && !hasEnded(session);
  const hasWaiting = Boolean(useWaitingMessages(session.id).data?.items.length);
  const now = useNow();
  const { standstillOf, isPaused } = useStandstill();
  const standstill = standstillOf(session, now);
  const waiting = useWaitingApprovals();
  useTellMissing(waiting, t`requests of agents`);
  const approvals = waiting.data ?? [];
  const kept = useItemsOf(useKeptAnswers(), t`requests of agents`);
  const approval =
    approvals.find(({ sessionId }) => sessionId === session.id) ??
    (session.role === 'manager' ? approvals.find(isOfWorkerIn(session.projectId)) : undefined) ??
    kept.find(({ sessionId }) => sessionId === session.id);
  return (
    <RestsUnseen>
      <AttachArea draftName={sessionDraft(session.id)}>
        <PageWithBar head={<PageTitle isInHead>{revealHidden(session.title)}</PageTitle>}>
          <PagesOf sessionId={session.id}>
            <ChatAndArtifacts
              session={session}
              chat={(isShown) => (
                <RoomToRead>
                  <SuggestionArea session={session} draftName={sessionDraft(session.id)}>
                    <View flex={1} minH={0} overflow="hidden">
                      <SessionSummary
                        session={session}
                        computer={name}
                        standstill={standstill}
                        now={now}
                      />
                      {isRoomy ? null : <ProjectLine session={session} />}
                      <SessionGoal session={session} />
                      <SessionLoops session={session} />
                      <SessionTasks
                        tasks={session.tasks}
                        rests={session.state !== 'working' || session.continues !== undefined}
                      />
                      <Conversation>
                        <QuoteInto draftName={sessionDraft(session.id)}>
                          <SessionTimeline
                            key={from ?? 'end'}
                            session={session}
                            standsStill={standstill !== undefined}
                            from={from}
                            isShown={isShown}
                          />
                        </QuoteInto>
                      </Conversation>
                      <AboveBar
                        urgent={<WaitingCard approval={approval} />}
                        above={
                          <>
                            <EverythingAllowed session={session} />
                            <PhoneOfSession session={session} />
                            <RunningSites session={session} computer={name} />
                            {away ? (
                              <Notice
                                title={t`${name} is not connected`}
                                message={t`The agent may still work there. What it does shows up when the computer is back.`}
                              />
                            ) : null}
                            {!isOff && isPaused(session.nodeId) ? (
                              <PausedHere computer={name} />
                            ) : null}
                            {isOff && (away || hasWaiting) ? (
                              <WakeOffer
                                computer={computer}
                                inGap="$2"
                                then={t`What you send meanwhile waits for it.`}
                              />
                            ) : null}
                            <SharedTask session={session} />
                            <AskAgain session={session} />
                            <LaterMessages sessionId={session.id} />
                            <WaitingMessages session={session} computer={name} />
                            <QueuedMessages session={session} computer={name} away={away} />
                            <PlannedPrompts session={session} />
                          </>
                        }
                      />
                    </View>
                    <FieldBar>
                      {session.worktree?.removed ? (
                        <WorktreeGone session={session} />
                      ) : (
                        <Composer session={session} computer={name} />
                      )}
                    </FieldBar>
                  </SuggestionArea>
                </RoomToRead>
              )}
            />
          </PagesOf>
        </PageWithBar>
      </AttachArea>
    </RestsUnseen>
  );
}

export function SessionPage({ sessionId }: { readonly sessionId: string }) {
  const from = sequenceOf(useAddressHere()['at']);
  useWaitingMessages(sessionId);
  return (
    <View key={sessionId} flex={1} bg="$background">
      <QueryView
        query={useSession(sessionId)}
        loading={t`Loading the session…`}
        failed={t`Could not load the session`}
      >
        {(session) => (
          <NextMessageArea>
            <LoadedSession session={session} from={from} />
          </NextMessageArea>
        )}
      </QueryView>
    </View>
  );
}

export function SessionScreen() {
  const { sessionId, view } = useLocalSearchParams<{ sessionId: string; view?: string }>();
  return (
    <BesideList list="/agents" itemId={sessionId} alsoShown={(id) => addressWith(id, view)}>
      <SessionPage sessionId={sessionId} />
    </BesideList>
  );
}
