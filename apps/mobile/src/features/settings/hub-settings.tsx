import { Check, Minus, X } from '@tamagui/lucide-icons';
import { Section, StaleNotice } from '@tsynapse/ui';
import { Button, Spinner, View } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { useChangeSettings, useSettings, type SettingsChange } from './settings-queries';

type SwitchRowProps = {
  readonly label: string;
  readonly value: boolean | undefined;
  readonly saving: boolean;
  readonly onChange: (value: boolean) => void;
};

function SavingIcon() {
  return (
    <View width={16} height={16} items="center" justify="center">
      <Spinner size="small" color="$color" />
    </View>
  );
}

function SwitchRow({ label, value, saving, onChange }: SwitchRowProps) {
  const known = value !== undefined;
  const icon = known ? (value ? Check : X) : Minus;
  return (
    <Button
      justify="flex-start"
      role="switch"
      aria-label={label}
      aria-checked={value ?? false}
      aria-disabled={!known}
      aria-busy={saving}
      disabled={!known}
      icon={saving ? SavingIcon : icon}
      onPress={() => onChange(!value)}
    >
      {known ? (value ? 'Enabled' : 'Disabled') : 'No data'}
    </Button>
  );
}

export function HubSettings() {
  const { settings, unsaved, error, fetchStatus, refetch } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const problem =
    fetchStatus === 'paused' ? 'This device is offline.' : error ? failureMessage(error) : null;

  return (
    <>
      {problem ? <StaleNotice message={problem} onRetry={() => void refetch()} /> : null}
      <Section label="Alerts when devices come and go">
        <SwitchRow
          label="Device alerts"
          value={settings?.alertsEnabled}
          saving={unsaved.alertsEnabled !== undefined}
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
      </Section>
      <Section label="Wake-on-LAN">
        <SwitchRow
          label="Wake-on-LAN"
          value={settings?.wakeEnabled}
          saving={unsaved.wakeEnabled !== undefined}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
      </Section>
    </>
  );
}
