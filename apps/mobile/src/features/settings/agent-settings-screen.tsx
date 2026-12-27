import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { Group, Row, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';
import { ScrollView } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { limitsHref, loadHref } from '@/features/agents/agent-routes';
import { allowedCommands } from '@/features/agents/always/always-words';
import { HandOverSettings } from '@/features/agents/hand-over/hand-over-settings';
import { explains } from '@/explained/explained-sheet';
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
      {settings.agentAnswerMinutes ? null : <NeedsUpdate />}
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
            label={t`Agents go on`}
            icon="goOn"
            hint={t`After a restart or a limit`}
            value={settings.agentsGoOn}
            {...switchState(unsaved.agentsGoOn !== undefined, waits)}
            onChange={(agentsGoOn) => save({ agentsGoOn })}
          />
        </Group>
      )}
      {settings.agentsSuggestMessages === undefined ? null : (
        <Group>
          <SwitchRow
            label={t`Suggest messages`}
            icon="suggest"
            hint={t`Claude only, counts toward your limits`}
            value={settings.agentsSuggestMessages}
            {...switchState(unsaved.agentsSuggestMessages !== undefined, waits)}
            onChange={(agentsSuggestMessages) => save({ agentsSuggestMessages })}
          />
        </Group>
      )}
      {settings.removeDoneWorktrees === undefined ? null : (
        <Group>
          <SwitchRow
            label={t`Tidy worktrees`}
            icon="worktrees"
            hint={t`Removes finished ones`}
            onInfo={explains('worktrees')}
            value={settings.removeDoneWorktrees}
            {...switchState(unsaved.removeDoneWorktrees !== undefined, waits)}
            onChange={(removeDoneWorktrees) => save({ removeDoneWorktrees })}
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
            title={t`Accounts and limits`}
            icon="limits"
            onPress={() => router.push(limitsHref)}
          />
          <Row title={t`What agents take`} icon="load" onPress={() => router.push(loadHref)} />
          <Row title={t`Skills`} icon="skills" onPress={() => router.push('/settings/skills')} />
          <Row
            title={allowedCommands}
            icon="allowed"
            onPress={() => router.push('/settings/allowed-commands')}
          />
        </Group>
        <QueryView
          query={withData(query, settings)}
          loading={t`Loading settings…`}
          failed={t`Could not load the settings`}
          fits="content"
        >
          {(known) => <AgentSettings settings={known} unsaved={unsaved} waits={waits} />}
        </QueryView>
      </PageColumn>
    </ScrollView>
  );
}
