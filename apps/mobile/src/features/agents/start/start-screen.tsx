import { t } from '@lingui/core/macro';
import type { AgentSession, AgentWholePullRequest } from '@tsynapse/api';
import { EmptyState } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { View } from 'tamagui';

import { isUuid } from '@/components/is-uuid';
import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';

import { sequenceOf } from '../agent-routes';
import { attachedFrom, type Attached } from '../attachments/attachment';
import { whoIsOlder } from '../changes/change-queries';
import { markOf } from '../policies-for-new';
import { usePull } from '../pulls/pull-queries';
import { PullsObstacle } from '../pulls/pulls-obstacle';
import { useSession } from '../sessions/session-queries';
import { useAgentBranches } from '../worktrees/worktree-queries';

import { choiceIn, choicesOf, type FolderOn } from './choices';
import { useLastStartStore, type LastStart } from './last-start-store';
import { branchForPull, pullTask } from './pull-task';
import { startDraft, startOnPullDraft } from './start-draft';
import { StartForm } from './start-form';
import { useStartOptions } from './start-queries';

type StartProps = {
  readonly draftName: string;
  readonly prompt?: string;
  readonly attached?: readonly Attached[];
  readonly settings: LastStart;
  readonly place?: FolderOn | undefined;
  readonly once?: boolean;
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
  once,
}: StartProps) {
  return (
    <QueryView
      query={useStartOptions()}
      loading={t`Looking for agents on your computers…`}
      failed={t`Could not load your computers`}
    >
      {(options) =>
        options.length === 0 ? (
          <EmptyState
            title={t`No computers yet`}
            message={t`Add one with the plus under Devices.`}
          />
        ) : (
          <StartForm
            options={options}
            draftName={draftName}
            prompt={prompt}
            attached={attached}
            once={once}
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
      loading={t`Loading the session…`}
      failed={t`Could not load the session`}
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

function useSettingsForNew(): LastStart {
  const { hubUrl } = useHub();
  const settings = useLastStartStore((state) => state.byHub[hubUrl]) ?? nothingChosen;
  return { ...beforeAnySetting, ...settings };
}

function StartNew({ place }: { readonly place?: FolderOn | undefined }) {
  return <Start draftName={startDraft()} settings={useSettingsForNew()} place={place} />;
}

const askingFirst = ({ planFirst = false, choices }: LastStart): LastStart => ({
  policy: 'ask',
  planFirst,
  choices,
});

type StartInWorktreeProps = {
  readonly draftName: string;
  readonly pull: AgentWholePullRequest;
  readonly place: FolderOn;
};

function StartInWorktree({ draftName, pull, place }: StartInWorktreeProps) {
  const settings = useSettingsForNew();
  const [prompt] = useState(() => pullTask(pull));
  const query = useAgentBranches(place.nodeId, place.directory);
  const [isOlder, setOlder] = useState(false);
  if (!isOlder && whoIsOlder(query.error)) setOlder(true);
  const startFrom = (branch?: string) => (
    <Start
      once
      draftName={draftName}
      prompt={prompt}
      settings={pull.fork ? askingFirst(settings) : settings}
      place={{ ...place, branch }}
    />
  );
  if (isOlder) return startFrom();
  return (
    <QueryView
      query={query}
      loading={t`Looking for its branch…`}
      failed={t`Could not look for its branch`}
    >
      {({ items }) => startFrom(branchForPull(pull, items))}
    </QueryView>
  );
}

type PullPlace = { readonly projectId: string; readonly number: number };

function StartOnPull({ projectId, number }: PullPlace) {
  const query = usePull({ projectId, number });
  return (
    <QueryView
      query={query}
      loading={t`Asking GitHub…`}
      failed={t`Could not load the pull request`}
    >
      {({ pullRequest, obstacle = 'unreachable', nodeId, directory }) =>
        pullRequest && nodeId && directory ? (
          <StartInWorktree
            draftName={startOnPullDraft(projectId, number)}
            pull={pullRequest}
            place={{ nodeId, directory }}
          />
        ) : (
          <PullsObstacle
            projectId={projectId}
            obstacle={obstacle}
            nodeId={nodeId}
            look={query.refetch}
          />
        )
      }
    </QueryView>
  );
}

type Address = {
  readonly from?: string;
  readonly on?: string;
  readonly in?: string;
  readonly project?: string;
  readonly pull?: string;
};

function StartFor({ from, on: nodeId, in: directory, project, pull }: Address) {
  const number = sequenceOf(pull);
  if (from) return <StartAgain sessionId={from} />;
  if (isUuid(project) && number) return <StartOnPull projectId={project} number={number} />;
  return <StartNew place={nodeId && directory ? { nodeId, directory } : undefined} />;
}

export function StartScreen() {
  return (
    <View flex={1} bg="$background">
      <StartFor {...useLocalSearchParams<Address>()} />
    </View>
  );
}
