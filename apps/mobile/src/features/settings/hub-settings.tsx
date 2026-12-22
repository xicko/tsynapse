import { Check, Minus, X } from '@tamagui/lucide-icons';
import { Section, StaleNotice } from '@tsynapse/ui';
import { Button } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { useChangeSettings, useSettings, type SettingsChange } from './settings-queries';

type SwitchRowProps = {
  readonly label: string;
  readonly value: boolean | undefined;
  readonly onChange: (value: boolean) => void;
};

function SwitchRow({ label, value, onChange }: SwitchRowProps) {
  const known = value !== undefined;
  return (
    <Button
      justify="flex-start"
      role="switch"
      aria-label={label}
      aria-checked={value ?? false}
      aria-disabled={!known}
      disabled={!known}
      icon={known ? (value ? Check : X) : Minus}
      onPress={() => onChange(!value)}
    >
      {known ? (value ? 'Enabled' : 'Disabled') : 'No data'}
    </Button>
  );
}

export function HubSettings() {
  const { settings, error, fetchStatus, refetch } = useSettings();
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
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
      </Section>
      <Section label="Wake-on-LAN">
        <SwitchRow
          label="Wake-on-LAN"
          value={settings?.wakeEnabled}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
      </Section>
    </>
  );
}
