import { EmptyState, Group, Reveal, Row, StaleNotice, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';
import { ScrollView } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { limitsHref, loadHref } from '@/features/agents/agent-routes';
import { HandOverSettings } from '@/features/agents/hand-over/hand-over-settings';
import { useProblem } from '@/queries/use-problem';

import { AnswerTime } from './answer-time';
import { HistoryTime } from './history-time';
import { MorningTime } from './morning-time';
import { NewAgents } from './new-agents';
import type { SettingsChange } from './settings-change';
import { useChangeSettings, useSettings } from './settings-queries';

export function AgentSettingsScreen() {
  const { settings, unsaved, waits, error, refetch } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const problem = useProblem(error);
  const isOldHub = settings !== undefined && !settings.agentAnswerMinutes;

  return (
    <ScrollView bg="$background" contentContainerStyle={{ grow: 1 }}>
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <Reveal open={problem !== undefined} inGap="$5">
          <StaleNotice message={problem ?? ''} onRetry={() => void refetch()} />
        </Reveal>
        {isOldHub ? (
          <EmptyState
            title="The hub needs an update"
            message="It runs an older version of tsynapse, which has no settings for agents yet."
          />
        ) : null}
        <Reveal open={settings?.agentPolicies !== undefined} inGap="$5">
          {settings ? (
            <NewAgents
              settings={settings}
              waits={unsaved.agentPolicies !== undefined && waits}
              onChange={save}
            />
          ) : null}
        </Reveal>
        <Reveal open={settings?.agentsGoOn !== undefined} inGap="$5">
          <Group>
            <SwitchRow
              label="Agents go on by themselves"
              hint="After a restart of their computer, and when a usage limit is reset"
              value={settings?.agentsGoOn}
              {...switchState(unsaved.agentsGoOn !== undefined, waits)}
              onChange={(agentsGoOn) => save({ agentsGoOn })}
            />
          </Group>
        </Reveal>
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
        <HandOverSettings goesOn={settings?.agentsGoOn === true} />
        <Reveal open={settings?.morningAt !== undefined} inGap="$5">
          {settings?.morningAt === undefined ? null : (
            <MorningTime
              at={settings.morningAt}
              waits={unsaved.morningAt !== undefined && waits}
              onChange={(morningAt) => save({ morningAt })}
            />
          )}
        </Reveal>
        <Reveal open={Boolean(settings?.agentAnswerMinutes)} inGap="$5">
          {settings?.agentAnswerMinutes ? (
            <AnswerTime
              minutes={settings.agentAnswerMinutes}
              waits={unsaved.agentAnswerMinutes !== undefined && waits}
              onChange={(agentAnswerMinutes) => save({ agentAnswerMinutes })}
            />
          ) : null}
        </Reveal>
        <Reveal open={settings?.agentHistoryDays !== undefined} inGap="$5">
          {settings?.agentHistoryDays === undefined ? null : (
            <HistoryTime
              days={settings.agentHistoryDays}
              waits={unsaved.agentHistoryDays !== undefined && waits}
              onChange={(agentHistoryDays) => save({ agentHistoryDays })}
            />
          )}
        </Reveal>
      </PageColumn>
    </ScrollView>
  );
}
