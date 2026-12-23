import { Group, StaleNotice, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useProblem } from '@/queries/use-problem';

import { AnswerTime } from './answer-time';
import { HistoryTime } from './history-time';
import { useChangeSettings, useSettings, type SettingsChange } from './settings-queries';

export function HubSettings() {
  const { settings, unsaved, waits, error, refetch } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const problem = useProblem(error);

  return (
    <>
      {problem ? <StaleNotice message={problem} onRetry={() => void refetch()} /> : null}
      <Group>
        <SwitchRow
          label="Device alerts"
          hint="A message when a device comes or goes"
          value={settings?.alertsEnabled}
          {...switchState(unsaved.alertsEnabled !== undefined, waits)}
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
        <SwitchRow
          label="Wake-on-LAN"
          hint="Lets this hub turn on sleeping computers"
          value={settings?.wakeEnabled}
          {...switchState(unsaved.wakeEnabled !== undefined, waits)}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
        {settings && settings.quietWhileInUse === undefined ? null : (
          <SwitchRow
            label="Quiet while a computer is in use"
            hint="What the computer shows reaches phones without a sound. Approvals always ring"
            value={settings?.quietWhileInUse}
            {...switchState(unsaved.quietWhileInUse !== undefined, waits)}
            onChange={(quietWhileInUse) => save({ quietWhileInUse })}
          />
        )}
        {settings?.agentsGoOn === undefined ? null : (
          <SwitchRow
            label="Agents go on by themselves"
            hint="After a restart of their computer, and when a usage limit is reset"
            value={settings.agentsGoOn}
            {...switchState(unsaved.agentsGoOn !== undefined, waits)}
            onChange={(agentsGoOn) => save({ agentsGoOn })}
          />
        )}
      </Group>
      {settings?.agentAnswerMinutes ? (
        <AnswerTime
          minutes={settings.agentAnswerMinutes}
          waits={unsaved.agentAnswerMinutes !== undefined && waits}
          onChange={(agentAnswerMinutes) => save({ agentAnswerMinutes })}
        />
      ) : null}
      {settings?.agentHistoryDays === undefined ? null : (
        <HistoryTime
          days={settings.agentHistoryDays}
          waits={unsaved.agentHistoryDays !== undefined && waits}
          onChange={(agentHistoryDays) => save({ agentHistoryDays })}
        />
      )}
    </>
  );
}
