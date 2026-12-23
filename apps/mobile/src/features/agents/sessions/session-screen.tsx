import type { AgentSession } from '@tsynapse/api';
import { useLocalSearchParams } from 'expo-router';
import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { View } from 'tamagui';

import { WakeOffer } from '@/features/files/wake-offer';
import { BesideList } from '@/navigation/details/beside-list';
import { PageTitle } from '@/navigation/details/page-title';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { ApprovalCard } from '../approvals/approval-card';
import { useWaitingApprovals } from '../approvals/approval-queries';
import { BottomBar } from '../bottom-bar';
import { Notice } from '../notice';
import { hasEnded } from '../overview/arrange-sessions';
import { standstillOf } from '../standstill';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';

import { AskAgain } from './ask-again';
import { Composer } from './composer';
import { useSession } from './session-queries';
import { SessionSummary } from './session-summary';
import { SessionTimeline } from './session-timeline';
import { WaitingMessages } from './waiting-messages';

function WaitingApproval({ sessionId }: { readonly sessionId: string }) {
  const { data } = useWaitingApprovals();
  const approval = data?.find((waiting) => waiting.sessionId === sessionId);
  return approval ? <ApprovalCard key={approval.id} approval={approval} /> : null;
}

function LoadedSession({ session }: { readonly session: AgentSession }) {
  const computers = useComputers();
  const name = computers.nameOf(session.nodeId);
  const computer = computers.get(session.nodeId);
  const away = computer?.connected === false && !hasEnded(session);
  const now = useNow();
  const standstill = standstillOf(session, computer, now);
  return (
    <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
      <PageTitle>{revealHidden(session.title)}</PageTitle>
      <SessionSummary session={session} computer={name} standstill={standstill} now={now} />
      <View flex={1}>
        <SessionTimeline session={session} />
      </View>
      <BottomBar>
        {away ? (
          <>
            <Notice
              title={`${name} is not connected`}
              message="The agent may still work there. What it does shows up when the computer is back."
            />
            <WakeOffer computer={computer} />
          </>
        ) : null}
        <WaitingApproval sessionId={session.id} />
        <AskAgain session={session} />
        <WaitingMessages session={session} computer={name} />
        <Composer session={session} computer={name} />
      </BottomBar>
    </KeyboardAvoidingView>
  );
}

export function SessionPage({ sessionId }: { readonly sessionId: string }) {
  return (
    <View key={sessionId} flex={1} bg="$background">
      <QueryView
        query={useSession(sessionId)}
        loading="Loading the session…"
        failed="Could not load the session"
      >
        {(session) => <LoadedSession session={session} />}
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
