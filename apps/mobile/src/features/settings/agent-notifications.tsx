import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { Group, Reveal, Row, Section, SwitchRow } from '@tsynapse/ui';
import { router } from 'expo-router';

import { switchState } from '@/changes/switch-state';
import { explains } from '@/explained/explained-sheet';

import type { SettingsChange } from './settings-change';

type AgentNotificationsProps = {
  readonly settings: Settings | undefined;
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
  return (
    <Reveal open={settings?.sumUpNotifications !== undefined} inGap="$5">
      <Section label={t`Notifications`}>
        <Group>
          <SwitchRow
            label={t`Sum up late ones`}
            icon="sumUp"
            hint={t`The texts go to Anthropic or OpenAI`}
            onInfo={explains('notifications')}
            value={settings?.sumUpNotifications ?? false}
            {...switchState(unsaved.sumUpNotifications !== undefined, waits)}
            onChange={(sumUpNotifications) => onChange({ sumUpNotifications })}
          />
          {settings?.agentsReadNotifications === undefined ? null : (
            <SwitchRow
              label={t`Let agents read them`}
              icon="read"
              hint={t`The texts go to Anthropic or OpenAI`}
              value={settings.agentsReadNotifications}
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
      </Section>
    </Reveal>
  );
}
