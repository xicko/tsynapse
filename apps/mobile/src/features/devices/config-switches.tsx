import type { Device } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { useChangeConfig, useUnsavedConfig } from './device-config';
import { Problem } from './problem';

type ConfigSwitchesProps = {
  readonly device: Device;
};

export function ConfigSwitches({ device }: ConfigSwitchesProps) {
  const unsaved = useUnsavedConfig()(device.id);
  const { change, error } = useChangeConfig(device.id);
  const { batterySyncEnabled, alertsEnabled } = device.config;
  return (
    <YStack gap="$2">
      <Group>
        <SwitchRow
          label="Battery sync"
          value={batterySyncEnabled}
          saving={unsaved.batterySyncEnabled !== undefined}
          onChange={(value) => void change({ batterySyncEnabled: value })}
        />
        <SwitchRow
          label="Online and offline alerts"
          value={alertsEnabled}
          saving={unsaved.alertsEnabled !== undefined}
          onChange={(value) => void change({ alertsEnabled: value })}
        />
      </Group>
      <Problem message={error ? failureMessage(error) : undefined} />
    </YStack>
  );
}
