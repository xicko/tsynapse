import type { Device, DeviceConfig } from '@tsynapse/api';
import { ChoiceGroup } from '@tsynapse/ui';
import { View } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetOpen } from '@/components/use-sheet-open';
import { ChoiceRow } from '@/features/agents/start/choice-row';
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
  const { setting, label, options, agrees } = question;
  const { change: unsaved, waits } = useUnsavedConfig()(device.id);
  const { change, error } = useConfigSwitch(device.id);
  const choose = async (value: Values[Key]) => {
    if (value === selected) return;
    if (!agrees || (await agrees(value, device))) change({ [setting]: value });
  };
  return (
    <>
      <YStack role="radiogroup" aria-label={label}>
        {options.map(({ value, title, explanation }) => (
          <ChoiceRow
            key={value}
            kind="radio"
            label={title}
            explanation={explanation}
            chosen={value === chosen}
            onPress={() => setPicked(value)}
          />
        ))}
      </YStack>
      <Text fontSize="$2" color="$textMuted">
        {note}
      </Text>
      <FormButtons
        submitLabel="Save"
        icon={Check}
        busy={saving}
        problem={error ? failureMessage(error) : undefined}
        onCancel={() => void close()}
        onSubmit={() => void save()}
      />
    </View>
  );
}
