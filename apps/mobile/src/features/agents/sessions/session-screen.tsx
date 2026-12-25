import type { AgentSession } from '@tsynapse/api';
import { useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { WakeOffer } from '@/features/files/wake-offer';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { sequenceOf } from '../agent-routes';
import { ApprovalCard } from '../approvals/approval-card';
import { useWaitingApprovals } from '../approvals/approval-queries';
import { AttachArea } from '../attachments/attach-area';
import { BottomBar, PageWithBar } from '../bottom-bar';
import { Notice } from '../notice';
import { hasEnded } from '../overview/arrange-sessions';
import { QueuedMessages } from '../queue/queued-messages';
import { standstillOf } from '../standstill';
import { SuggestionArea } from '../suggestions/suggestion-area';
import { SessionTasks } from '../tasks/session-tasks';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';
import { WorktreeGone } from '../worktrees/worktree-details';

import { AskAgain } from './ask-again';
import { Composer, draftOf } from './composer';
import { useSession } from './session-queries';
import { SessionSummary } from './session-summary';
import { SessionTimeline } from './session-timeline';
import { WaitingMessages } from './waiting-messages';

function WaitingApproval({ sessionId }: { readonly sessionId: string }) {
  const { data } = useWaitingApprovals();
  const approval = data?.find((waiting) => waiting.sessionId === sessionId);
  return approval ? <ApprovalCard key={approval.id} approval={approval} /> : null;
}

type LoadedSessionProps = { readonly session: AgentSession; readonly from: number | undefined };

function LoadedSession({ session, from }: LoadedSessionProps) {
  const computers = useComputers();
  const name = computers.nameOf(session.nodeId);
  const computer = computers.get(session.nodeId);
  const away = computer?.connected === false && !hasEnded(session);
  const now = useNow();
  const standstill = standstillOf(session, computer, now);
  return (
    <AttachArea draftName={draftOf(session.id)}>
      <PageWithBar>
        <PageTitle>{revealHidden(session.title)}</PageTitle>
        <SuggestionArea session={session} draftName={draftOf(session.id)}>
          <SessionSummary session={session} computer={name} standstill={standstill} now={now} />
          <SessionTasks tasks={session.tasks} />
          <View flex={1}>
            <SessionTimeline
              key={from ?? 'end'}
              session={session}
              standsStill={standstill !== undefined}
              from={from}
            />
          </View>
          <BottomBar>
            {away ? (
              <>
                <Notice
                  title={`${name} is not connected`}
                  message="The agent may still work there. What it does shows up when the computer is back."
                />
                <WakeOffer computer={computer} inGap="$2" />
              </>
            ) : null}
            <WaitingApproval sessionId={session.id} />
            <AskAgain session={session} />
            <WaitingMessages session={session} computer={name} />
            <QueuedMessages session={session} computer={name} away={away} />
            {session.worktree?.removed ? (
              <WorktreeGone session={session} />
            ) : (
              <Composer session={session} computer={name} />
            )}
          </BottomBar>
        </SuggestionArea>
      </PageWithBar>
    </AttachArea>
  );
}

export function SessionPage({ sessionId }: { readonly sessionId: string }) {
  const from = sequenceOf(useLocalSearchParams()['at']);
  return (
    <View key={sessionId} flex={1} bg="$background">
      <QueryView
        query={useSession(sessionId)}
        loading="Loading the session…"
        failed="Could not load the session"
      >
        {(session) => <LoadedSession session={session} from={from} />}
      </QueryView>
    </View>
  );
}

export function SessionScreen() {
  const { sessionId } = useLocalSearchParams<{ sessionId: string }>();
  return (
    <BesideList list="/agents" itemId={sessionId}>
      <SessionPage sessionId={sessionId} />
    </BesideList>
  );
}
