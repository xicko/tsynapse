import type { AgentSession } from '@tsynapse/api';
import { EmptyState } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';

import { attachedFrom, type Attached } from '../attachments/attachment';
import { markOf } from '../policies-for-new';
import { useSession } from '../sessions/session-queries';

import { choiceIn, choicesOf, type FolderOn } from './choices';
import { useLastStartStore, type LastStart } from './last-start-store';
import { startDraft } from './start-draft';
import { StartForm } from './start-form';
import { useStartOptions } from './start-queries';

type StartProps = {
  readonly draftName: string;
  readonly prompt?: string;
  readonly attached?: readonly Attached[];
  readonly settings: LastStart;
  readonly place?: FolderOn | undefined;
};

const nothingChosen: LastStart = { choices: {} };
const beforeAnySetting = { mark: markOf({}) };
const nothingAttached: readonly Attached[] = [];

function Start({
  draftName,
  prompt = '',
  attached = nothingAttached,
  settings,
  place,
}: StartProps) {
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
            draftName={draftName}
            prompt={prompt}
            attached={attached}
            initial={
              place
                ? { ...settings, choices: choiceIn(place, settings.choices, options) }
                : settings
            }
          />
        )
      }
    </QueryView>
  );
}

function settingsOf(session: AgentSession): LastStart {
  const { approvalPolicy: policy, planning: planFirst = false } = session;
  return { policy, planFirst, choices: choicesOf([session]) };
}

function StartAgain({ sessionId }: { readonly sessionId: string }) {
  return (
    <QueryView
      query={useSession(sessionId)}
      loading="Loading the session…"
      failed="Could not load the session"
    >
      {(session) => (
        <Start
          draftName={startDraft(sessionId)}
          prompt={session.prompt}
          attached={attachedFrom(session.attachments ?? [])}
          settings={settingsOf(session)}
        />
      )}
    </QueryView>
  );
}

function StartNew({ place }: { readonly place?: FolderOn | undefined }) {
  const { hubUrl } = useHub();
  const settings = useLastStartStore((state) => state.byHub[hubUrl]) ?? nothingChosen;
  return (
    <Start draftName={startDraft()} settings={{ ...beforeAnySetting, ...settings }} place={place} />
  );
}

export function StartScreen() {
  const { from, ...address } = useLocalSearchParams<{ from?: string; on?: string; in?: string }>();
  const { on: nodeId, in: directory } = address;
  const place = nodeId && directory ? { nodeId, directory } : undefined;
  return (
    <View flex={1} bg="$background">
      {from ? <StartAgain sessionId={from} /> : <StartNew place={place} />}
    </View>
  );
}
