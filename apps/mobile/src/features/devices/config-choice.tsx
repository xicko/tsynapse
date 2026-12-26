import { Check } from '@tamagui/lucide-icons';
import type { DeviceConfig } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { useState } from 'react';
import { Text } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetOpen } from '@/components/use-sheet-open';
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
  readonly deviceId: string;
  readonly setting: Key;
  readonly label: string;
  readonly options: readonly ConfigOption<Values[Key]>[];
  readonly note: string;
  readonly close: () => Promise<unknown>;
};

export function ConfigChoice<Key extends Setting>({
  device,
  question,
  selected,
}: ConfigChoiceProps<Key>) {
  const { data: device } = useDevice(deviceId);
  const { change, saving, error } = useChangeConfig(deviceId);
  const [picked, setPicked] = useState<Values[Key]>();
  const open = useSheetOpen();
  const current = device?.config[setting];
  const chosen = picked ?? current;

  const save = async () => {
    if (saving) return;
    if (picked !== undefined && picked !== current) {
      if (!(await change({ [setting]: picked }))) return;
      const title = options.find(({ value }) => value === picked)?.title;
      showToast({ title: title ?? 'Saved', message: device?.displayName });
    }
    if (open.current) await close();
  };
  return (
    <>
      <SheetScroll>
        <ChoiceList<Values[Key]>
          label={label}
          choices={options.map(({ value, title, explanation }) => ({
            value,
            label: title,
            explanation,
          }))}
          selected={chosen as Values[Key] | undefined}
          onSelect={(value) => setPicked(value)}
        />
        <Text fontSize="$2" color="$textMuted">
          {note}
        </Text>
      </SheetScroll>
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
