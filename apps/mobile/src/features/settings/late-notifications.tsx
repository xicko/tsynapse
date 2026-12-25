import type { Settings } from '@tsynapse/api';
import { ListChecks } from '@tamagui/lucide-icons';
import { Group, Reveal, Row, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { openSummaryApps } from '@/features/notifications/summary-apps-sheet';

type LateNotificationsProps = {
  readonly settings: Settings | undefined;
  readonly unsaved: boolean;
  readonly waits: boolean;
  readonly onChange: (sumUpNotifications: boolean) => void;
};

export function LateNotifications({ settings, unsaved, waits, onChange }: LateNotificationsProps) {
  return (
    <Reveal open={settings?.sumUpNotifications !== undefined} inGap="$5">
      <Group>
        <SwitchRow
          label="Sum up late notifications"
          hint="When a device was away, an agent on one of your computers says in a few sentences what matters. For this, the texts of the notifications go to Anthropic or OpenAI."
          value={settings?.sumUpNotifications ?? false}
          {...switchState(unsaved, waits)}
          onChange={onChange}
        />
        <Row
          title="Apps in a Summary"
          detail="Which ones an agent may read"
          icon={ListChecks}
          onPress={openSummaryApps}
        />
      </Group>
    </Reveal>
  );
}
