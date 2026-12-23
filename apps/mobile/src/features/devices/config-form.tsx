import { BottomSheet, Button, showToast, TextField } from '@tsynapse/ui';
import { Check, Trash2 } from '@tamagui/lucide-icons';
import { useEffect, useRef, useState, type ComponentProps } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, XStack, YStack } from 'tamagui';

import { failureMessage, fieldErrors } from '@/hub/failure';

import { useChangeConfig, type ConfigChange } from './device-config';
import { useDevice } from './devices-queries';

const half = { grow: 1, shrink: 1, flexBasis: 0 } as const;

type Field = 'macAddress' | 'adbPort' | 'name';

export type ConfigSheet = {
  readonly payload: { readonly deviceId: string };
  readonly returnValue: ConfigChange | undefined;
};

type Suggestion = {
  readonly title: string;
  readonly icon: typeof Check;
  readonly values: ConfigChange;
};

type ConfigFormProps = {
  readonly sheetId: 'adb-port-sheet' | 'device-name-sheet' | 'mac-address-sheet';
  readonly deviceId: string;
  readonly title: string;
  readonly label: string;
  readonly name: Field;
  readonly savedMessage: string;
  readonly removal: ConfigChange;
  readonly automatic?: string | undefined;
  readonly parse: (input: string) => ConfigChange | { readonly problem: string };
  readonly input: Pick<
    ComponentProps<typeof TextField>,
    'hint' | 'placeholder' | 'inputMode' | 'maxLength' | 'autoCapitalize'
  >;
  readonly suggestions?: readonly Suggestion[];
};

export function ConfigForm({
  sheetId,
  deviceId,
  title,
  label,
  name,
  savedMessage,
  removal,
  automatic,
  parse,
  input,
  suggestions = [],
}: ConfigFormProps) {
  const { data: device } = useDevice(deviceId);
  const { change, saving, error } = useChangeConfig(deviceId);
  const [typed, setTyped] = useState<string>();
  const [problem, setProblem] = useState<string>();
  const current = device?.config[name];
  const open = useRef(false);
  const refusal = error ? (fieldErrors(error)[name] ?? failureMessage(error)) : undefined;

  useEffect(() => {
    open.current = true;
    return () => {
      open.current = false;
    };
  }, []);

  const save = async (values: ConfigChange, message: string) => {
    if (saving) return;
    setProblem(undefined);
    if (!(await change(values))) return;
    if (open.current) await SheetManager.hide(sheetId, { payload: values });
    showToast({ title: message, message: values.name || device?.displayName });
  };

  const submit = () => {
    const parsed = parse(typed ?? String(current ?? ''));
    if ('problem' in parsed) setProblem(parsed.problem);
    else void save(parsed, savedMessage);
  };

  return (
    <BottomSheet id={sheetId} title={title} subtitle={device?.displayName}>
      <TextField
        autoCapitalize="none"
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
      />
      {automatic ? (
        <Text fontSize="$2" color="$textMuted">
          {current === undefined
            ? `Automatic: ${automatic} It is used while nothing is typed here.`
            : `Automatic: ${automatic} It is not used, because another one is typed here.`}
        </Text>
      ) : null}
      {suggestions.length > 0 ? (
        <YStack gap="$2">
          {suggestions.map(({ title: suggested, icon, values }) => (
            <Button
              key={suggested}
              justify="flex-start"
              icon={icon}
              onPress={() => void save(values, savedMessage)}
            >
              {suggested}
            </Button>
          ))}
        </YStack>
      ) : null}
      <XStack gap="$3">
        {current === undefined ? null : (
          <Button
            {...half}
            icon={Trash2}
            disabled={saving}
            onPress={() =>
              void save(removal, automatic ? `${label} is automatic again` : `${label} removed`)
            }
          >
            {automatic ? 'Use automatic' : 'Remove'}
          </Button>
        )}
        <Button {...half} look="primary" icon={Check} busy={saving} onPress={submit}>
          {saving ? 'Saving…' : 'Save'}
        </Button>
      </XStack>
    </BottomSheet>
  );
}
