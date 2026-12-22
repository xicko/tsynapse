import type { AgentSession } from '@tsynapse/api';
import { EmptyState } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';

import { useSession } from '../sessions/session-queries';

import { choicesOf, stillPossible } from './choices';
import { useLastStartStore, type LastStart } from './last-start-store';
import { StartForm } from './start-form';
import { useStartOptions } from './start-queries';

type StartProps = { readonly prompt?: string; readonly settings: LastStart };

const nothingChosen: LastStart = { policy: 'ask', choices: {} };

function Start({ prompt = '', settings }: StartProps) {
  return (
    <QueryView
      query={useStartOptions()}
      loading="Looking for agents on your computers…"
      failed="Could not load your computers"
    >
      {(options) =>
        options.length === 0 ? (
          <EmptyState
            title="No computers yet"
            message="Run tsyn node on a computer and it appears here."
          />
        ) : (
          <StartForm
            options={options}
            initial={{
              prompt,
              policy: settings.policy,
              choices: stillPossible(settings.choices, options),
            }}
          />
        )
      }
    </QueryView>
  );
}

function settingsOf(session: AgentSession): LastStart {
  return { policy: session.approvalPolicy, choices: choicesOf([session]) };
}

function StartAgain({ sessionId }: { readonly sessionId: string }) {
  return (
    <QueryView
      query={useSession(sessionId)}
      loading="Loading the session…"
      failed="Could not load the session"
    >
      {(session) => <Start prompt={session.prompt} settings={settingsOf(session)} />}
    </QueryView>
  );
}

function StartNew() {
  const { hubUrl } = useHub();
  return <Start settings={useLastStartStore((state) => state.byHub[hubUrl]) ?? nothingChosen} />;
}

export function StartScreen() {
  const { from } = useLocalSearchParams<{ from?: string }>();
  return (
    <View flex={1} bg="$background">
      {from ? <StartAgain sessionId={from} /> : <StartNew />}
    </View>
  );
}
