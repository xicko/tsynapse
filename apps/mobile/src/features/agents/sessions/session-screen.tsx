import type { AgentSession } from '@tsynapse/api';
import { Stack, useLocalSearchParams } from 'expo-router';
import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { View } from 'tamagui';

import { QueryView } from '@/queries/query-view';

import { ApprovalCard } from '../approvals/approval-card';
import { useWaitingApprovals } from '../approvals/approval-queries';
import { BottomBar } from '../bottom-bar';
import { Notice } from '../notice';
import { hasEnded } from '../overview/arrange-sessions';
import { revealHidden } from '../text/plain-text';
import { useComputers } from '../use-computers';

import { Composer } from './composer';
import { useSession } from './session-queries';
import { SessionSummary } from './session-summary';
import { SessionTimeline } from './session-timeline';
import { useTimeline } from './timeline';

function WaitingApproval({ sessionId }: { readonly sessionId: string }) {
  const { data } = useWaitingApprovals();
  const approval = data?.find((waiting) => waiting.sessionId === sessionId);
  return approval ? <ApprovalCard key={approval.id} approval={approval} /> : null;
}

function LoadedSession({ session }: { readonly session: AgentSession }) {
  const computers = useComputers();
  const { newest, events, earlier } = useTimeline(session.id);
  const name = computers.nameOf(session.nodeId);
  const away = computers.get(session.nodeId)?.connected === false && !hasEnded(session);
  return (
    <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
      <Stack.Screen options={{ title: revealHidden(session.title) }} />
      <SessionSummary session={session} computer={name} />
      <View flex={1}>
        <QueryView query={newest} loading="Loading output…" failed="Could not load the output">
          {() => <SessionTimeline session={session} events={events} earlier={earlier} />}
        </QueryView>
      </View>
      <BottomBar>
        {away ? (
          <Notice
            title={`${name} is not connected`}
            message="The agent may still work there. What it does shows up when the computer is back."
          />
        ) : null}
        <WaitingApproval sessionId={session.id} />
        <Composer session={session} computer={name} />
      </BottomBar>
    </KeyboardAvoidingView>
  );
}

export function SessionScreen() {
  const { sessionId } = useLocalSearchParams<{ sessionId: string }>();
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
