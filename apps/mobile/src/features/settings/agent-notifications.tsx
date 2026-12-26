import type { Settings } from '@tsynapse/api';
import { ListChecks } from '@tamagui/lucide-icons';
import { Group, Reveal, Row, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { openSummaryApps } from '@/features/notifications/summary-apps-sheet';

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
      <Group>
        <SwitchRow
          label="Sum up late notifications"
          hint="When a device was away, an agent on one of your computers says in a few sentences what matters. For this, the texts of the notifications go to Anthropic or OpenAI."
          value={settings?.sumUpNotifications ?? false}
          {...switchState(unsaved.sumUpNotifications !== undefined, waits)}
          onChange={(sumUpNotifications) => onChange({ sumUpNotifications })}
        />
        {settings?.agentsReadNotifications === undefined ? null : (
          <SwitchRow
            label="Let agents read notifications"
            hint="So you can ask an agent about your messages. What it reads goes to Anthropic or OpenAI. Agents in auto or read only cannot do this."
            value={settings.agentsReadNotifications}
            {...switchState(unsaved.agentsReadNotifications !== undefined, waits)}
            onChange={(agentsReadNotifications) => onChange({ agentsReadNotifications })}
          />
        )}
        <Row
          title="Apps for Agents"
          detail="Which ones an agent may read"
          icon={ListChecks}
          onPress={openSummaryApps}
        />
      </Group>
    </Reveal>
  );
}
