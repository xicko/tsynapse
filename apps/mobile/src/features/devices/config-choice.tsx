import { t } from '@lingui/core/macro';
import type { Device, DeviceConfig } from '@tsynapse/api';
import { ChoiceGroup } from '@tsynapse/ui';
import { View } from 'tamagui';

import { useTrustRefusal } from '@/features/approvers/use-approvers';
import { failureMessage } from '@/hub/failure';

import { useConfigSwitch, useUnsavedConfig } from './device-config';

type Values = { readonly [Key in 'agentUse' | 'alwaysOn']: NonNullable<DeviceConfig[Key]> };
type Setting = keyof Values;

type ConfigOption<Value> = {
  readonly value: Value;
  readonly label: string;
  readonly explanation?: string;
};

export type ConfigQuestion<Key extends Setting> = {
  readonly setting: Key;
  readonly label: string;
  readonly options: readonly ConfigOption<Values[Key]>[];
  readonly givesMore?: readonly Values[Key][];
  readonly agrees?: (value: Values[Key], device: Device) => Promise<boolean>;
};

type ConfigChoiceProps<Key extends Setting> = {
  readonly device: Device;
  readonly question: ConfigQuestion<Key>;
  readonly selected: Values[Key];
};

export function ConfigChoice<Key extends Setting>({
  device,
  question,
  selected,
}: ConfigChoiceProps<Key>) {
  const { setting, label, options, givesMore = [], agrees } = question;
  const refusal = useTrustRefusal();
  const isRefused = (value: Values[Key]) =>
    refusal !== undefined && givesMore.indexOf(value) > givesMore.indexOf(selected);
  const mayChoose = options.filter(({ value }) => !isRefused(value));
  const { change: unsaved, waits } = useUnsavedConfig()(device.id);
  const { change, error } = useConfigSwitch(device.id);
  const choose = async (value: Values[Key]) => {
    if (value === selected) return;
    if (!agrees || (await agrees(value, device))) change({ [setting]: value });
  };
  return (
    <View py="$2">
      <ChoiceGroup<Values[Key]>
        label={label}
        choices={mayChoose}
        selected={selected}
        hint={
          waits && unsaved[setting] !== undefined
            ? t`Waits for the hub`
            : [
                options.find(({ value }) => value === selected)?.explanation,
                mayChoose.length < options.length ? refusal : undefined,
              ]
                .filter(Boolean)
                .join(' ')
        }
        error={error ? failureMessage(error) : undefined}
        onSelect={(value) => void choose(value)}
      />
    </View>
  );
}
