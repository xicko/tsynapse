import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { FieldNote, Group, Row, Section, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';

import { switchState } from '@/changes/switch-state';
import { explains } from '@/explained/explained-sheet';
import { useTrustRefusal } from '@/features/approvers/use-approvers';

import type { SettingsChange } from './settings-change';

type AgentNotificationsProps = {
  readonly settings: Settings;
  readonly unsaved: SettingsChange;
  readonly waits: boolean;
  readonly onChange: (change: SettingsChange) => void;
};

export function AgentNotifications({
  settings,
  unsaved,
  waits,
  onChange,
}: AgentNotificationsProps) {
  const refusal = useTrustRefusal();
  const { sumUpNotifications: sumsUp, agentsReadNotifications: agentsRead } = settings;
  if (sumsUp === undefined) return null;
  return (
    <Section label={t`Notifications`}>
      <Group>
        <SwitchRow
          label={t`Sum up late notifications`}
          icon="sumUp"
          hint={t`The texts go to Anthropic or OpenAI`}
          onInfo={explains('notifications')}
          value={sumsUp}
          disabled={!sumsUp && refusal !== undefined}
          {...switchState(unsaved.sumUpNotifications !== undefined, waits)}
          onChange={(sumUpNotifications) => onChange({ sumUpNotifications })}
        />
        {agentsRead === undefined ? null : (
          <SwitchRow
            label={t`Let agents read them`}
            icon="read"
            hint={t`The texts go to Anthropic or OpenAI`}
            value={agentsRead}
            disabled={!agentsRead && refusal !== undefined}
            {...switchState(unsaved.agentsReadNotifications !== undefined, waits)}
            onChange={(agentsReadNotifications) => onChange({ agentsReadNotifications })}
          />
        )}
        <Row
          title={t`Apps for agents`}
          icon="apps"
          onPress={() => router.push('/settings/agent-apps')}
        />
      </Group>
      <FieldNote hint={sumsUp && agentsRead !== false ? undefined : refusal} />
    </Section>
  );
}
