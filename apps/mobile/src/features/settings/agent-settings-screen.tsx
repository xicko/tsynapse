import type { Settings } from '@tsynapse/api';
import { EmptyState, Group, Row, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';
import { ScrollView } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { limitsHref, loadHref } from '@/features/agents/agent-routes';
import { HandOverSettings } from '@/features/agents/hand-over/hand-over-settings';
import { QueryView } from '@/queries/query-view';
import { withData } from '@/queries/with-data';

import { AnswerTime } from './answer-time';
import { HistoryTime } from './history-time';
import { MorningTime } from './morning-time';
import { NewAgents } from './new-agents';
import type { SettingsChange } from './settings-change';
import { useChangeSettings, useSettings } from './settings-queries';

type AgentSettingsProps = {
  readonly settings: Settings;
  readonly unsaved: SettingsChange;
  readonly waits: boolean;
};

function AgentSettings({ settings, unsaved, waits }: AgentSettingsProps) {
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  return (
    <>
      {settings.agentAnswerMinutes ? null : (
        <EmptyState
          title="The hub needs an update"
          message="It runs an older version of tsynapse, which has no settings for agents yet."
        />
      )}
      {settings.agentPolicies ? (
        <NewAgents
          settings={settings}
          waits={unsaved.agentPolicies !== undefined && waits}
          onChange={save}
        />
      ) : null}
      {settings.agentAnswerMinutes ? (
        <AnswerTime
          minutes={settings.agentAnswerMinutes}
          waits={unsaved.agentAnswerMinutes !== undefined && waits}
          onChange={(agentAnswerMinutes) => save({ agentAnswerMinutes })}
        />
      ) : null}
      {settings.morningAt === undefined ? null : (
        <MorningTime
          at={settings.morningAt}
          waits={unsaved.morningAt !== undefined && waits}
          onChange={(morningAt) => save({ morningAt })}
        />
      )}
      {settings.agentHistoryDays === undefined ? null : (
        <HistoryTime
          days={settings.agentHistoryDays}
          waits={unsaved.agentHistoryDays !== undefined && waits}
          onChange={(agentHistoryDays) => save({ agentHistoryDays })}
        />
      )}
      {settings.agentsGoOn === undefined ? null : (
        <Group>
          <SwitchRow
            label="Agents go on by themselves"
            hint="After a restart of their computer, and when a usage limit is reset"
            value={settings.agentsGoOn}
            {...switchState(unsaved.agentsGoOn !== undefined, waits)}
            onChange={(agentsGoOn) => save({ agentsGoOn })}
          />
        </Group>
      )}
      <HandOverSettings goesOn={settings.agentsGoOn === true} />
    </>
  );
}

export function AgentSettingsScreen() {
  const { query, settings, unsaved, waits } = useSettings();
  return (
    <ScrollView bg="$background" contentContainerStyle={{ grow: 1 }}>
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <Group>
          <Row
            title="Accounts and limits"
            detail="How much of each Claude and Codex account is used, and when it starts again"
            onPress={() => router.push(limitsHref)}
          />
          <Row
            title="What agents take"
            detail="How much of the processor and the memory of each computer goes to agents"
            onPress={() => router.push(loadHref)}
          />
          <Row
            title="Skills"
            detail="Which of your skills the sessions of Codex know"
            onPress={() => router.push('/settings/skills')}
          />
        </Group>
        <QueryView
          query={withData(query, settings)}
          loading="Loading settings…"
          failed="Could not load the settings"
          fits="content"
        >
          {(known) => <AgentSettings settings={known} unsaved={unsaved} waits={waits} />}
        </QueryView>
      </PageColumn>
    </ScrollView>
  );
}
