import { Check } from '@tamagui/lucide-icons';
import type { DeviceConfig } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetOpen } from '@/components/use-sheet-open';
import { ChoiceRow } from '@/features/agents/start/choice-row';
import { failureMessage } from '@/hub/failure';

import { useChangeConfig } from './device-config';
import { useDevice } from './devices-queries';

type Setting = 'agentUse' | 'alwaysOn';

export type ConfigOption<Value> = {
  readonly value: Value;
  readonly title: string;
  readonly explanation: string;
};

type ConfigChoiceProps<Key extends Setting> = {
  readonly deviceId: string;
  readonly setting: Key;
  readonly label: string;
  readonly options: readonly ConfigOption<NonNullable<DeviceConfig[Key]>>[];
  readonly note: string;
  readonly close: () => Promise<unknown>;
};

export function ConfigChoice<Key extends Setting>({
  deviceId,
  setting,
  label,
  options,
  note,
  close,
}: ConfigChoiceProps<Key>) {
  const { data: device } = useDevice(deviceId);
  const { change, saving, error } = useChangeConfig(deviceId);
  const [picked, setPicked] = useState<NonNullable<DeviceConfig[Key]>>();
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
      </SheetScroll>
      <FormButtons
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
        busy={saving}
        problem={error ? failureMessage(error) : undefined}
        onCancel={() => void close()}
        onSubmit={() => void save()}
      />
    </>
  );
}
