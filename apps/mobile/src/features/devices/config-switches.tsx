import type { Device } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { failureMessage } from '@/hub/failure';

import { useConfigSwitch, useUnsavedConfig } from './device-config';
import { Problem } from './problem';

type ConfigSwitchesProps = {
  readonly device: Device;
};

export function ConfigSwitches({ device }: ConfigSwitchesProps) {
  const { change: unsaved, waits } = useUnsavedConfig()(device.id);
  const { change, error } = useConfigSwitch(device.id);
  const stateOf = (setting: 'batterySyncEnabled' | 'alertsEnabled') =>
    switchState(unsaved[setting] !== undefined, waits);
  const { batterySyncEnabled, alertsEnabled } = device.config;
  return (
    <YStack gap="$2">
      <Group>
        <SwitchRow
          label="Battery sync"
          value={batterySyncEnabled}
          {...stateOf('batterySyncEnabled')}
          onChange={(value) => change({ batterySyncEnabled: value })}
        />
        <SwitchRow
          label="Online and offline alerts"
          value={alertsEnabled}
          {...stateOf('alertsEnabled')}
          onChange={(value) => change({ alertsEnabled: value })}
        />
      </Group>
      <Problem message={error ? failureMessage(error) : undefined} />
    </YStack>
  );
}
