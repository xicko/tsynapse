import { BottomSheet, showToast, TextField } from '@tsynapse/ui';
import { Check, Trash2 } from '@tamagui/lucide-icons';
import { useState, type ComponentProps, type ReactNode } from 'react';
import { SheetManager, type Sheets } from 'react-native-actions-sheet';
import { Button, Spinner, XStack } from 'tamagui';

import { failureMessage, fieldErrors } from '@/hub/failure';

import { useChangeConfig, type ConfigChange } from './device-config';
import { useDevice } from './devices-queries';

const half = { grow: 1, shrink: 1, flexBasis: 0 } as const;

type Field = 'macAddress' | 'adbPort';

type ConfigFormProps = {
  readonly sheetId: keyof Sheets;
  readonly deviceId: string;
  readonly title: string;
  readonly label: string;
  readonly name: Field;
  readonly savedMessage: string;
  readonly removal: ConfigChange;
  readonly parse: (input: string) => ConfigChange | { readonly problem: string };
  readonly input: Pick<
    ComponentProps<typeof TextField>,
    'hint' | 'placeholder' | 'inputMode' | 'maxLength'
  >;
  readonly children?: (choose: (change: ConfigChange) => void) => ReactNode;
};

export function ConfigForm({
  sheetId,
  deviceId,
  title,
  label,
  name,
  savedMessage,
  removal,
  parse,
  input,
  children,
}: ConfigFormProps) {
  const { data: device } = useDevice(deviceId);
  const { change, saving, error } = useChangeConfig(deviceId);
  const [typed, setTyped] = useState<string>();
  const [problem, setProblem] = useState<string>();
  const current = device?.config[name];
  const refusal = error ? (fieldErrors(error)[name] ?? failureMessage(error)) : undefined;

  const save = async (values: ConfigChange, message: string) => {
    setProblem(undefined);
    if (!(await change(values))) return;
    await SheetManager.hide(sheetId);
    showToast({ title: message, message: device?.displayName });
  };

  const submit = () => {
    if (saving) return;
    const parsed = parse(typed ?? String(current ?? ''));
    if ('problem' in parsed) setProblem(parsed.problem);
    else void save(parsed, savedMessage);
  };

  return (
    <BottomSheet id={sheetId} title={title} subtitle={device?.displayName}>
      <TextField
        {...input}
        label={label}
        error={problem ?? refusal}
        value={typed ?? String(current ?? '')}
        onChangeText={(text) => {
          setTyped(text);
          setProblem(undefined);
        }}
        onSubmitEditing={submit}
        returnKeyType="done"
        autoCorrect={false}
        autoComplete="off"
        autoCapitalize="none"
      />
      {children?.((values) => void save(values, savedMessage))}
      <XStack gap="$3">
        {current === undefined ? null : (
          <Button
            {...half}
            icon={Trash2}
            disabled={saving}
            aria-disabled={saving}
            onPress={() => void save(removal, `${label} removed`)}
          >
            Remove
          </Button>
        )}
        <Button
          {...half}
          themeInverse
          icon={saving ? <Spinner size="small" color="$color" /> : Check}
          disabled={saving}
          aria-disabled={saving}
          aria-busy={saving}
          onPress={submit}
        >
          {saving ? 'Saving…' : 'Save'}
        </Button>
      </XStack>
    </BottomSheet>
  );
}
