import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Group, Problem, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { failureMessage } from '@/hub/failure';

import { useConfigSwitch, useUnsavedConfig } from './device-config';
import { hasBattery } from './device-facts';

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
        {hasBattery(device) ? (
          <SwitchRow
            label={t`Battery sync`}
            icon="battery"
            value={batterySyncEnabled}
            {...stateOf('batterySyncEnabled')}
            onChange={(value) => change({ batterySyncEnabled: value })}
          />
        ) : null}
        <SwitchRow
          label={t`Alerts`}
          icon="notifications"
          hint={
            hasBattery(device)
              ? t`Online, offline and an empty battery`
              : t`When it goes online or offline`
          }
          value={alertsEnabled}
          {...stateOf('alertsEnabled')}
          onChange={(value) => change({ alertsEnabled: value })}
        />
      </Group>
      <Problem>{error ? failureMessage(error) : undefined}</Problem>
    </YStack>
  );
}
