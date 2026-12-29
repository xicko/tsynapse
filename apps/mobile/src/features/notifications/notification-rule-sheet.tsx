import { t } from '@lingui/core/macro';
import { BottomSheet, ChoiceGroup, Text, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';

import { deviceChoices } from './device-choices';
import { useCreateRule, type NewRule } from './rules-queries';

const sheetId = 'notification-rule-sheet';
const everyDevice = '';
const shortText = 4;

type RuleKind = NewRule['kind'];
type Channel = {
  readonly id: string;
  readonly name: string;
  readonly appId: string;
  readonly appName: string;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'notification-rule-sheet': SheetDefinition<{
      payload: { readonly pattern: string; readonly channel: Channel | undefined } | undefined;
    }>;
  }
}

const kinds = [
  { value: 'text', label: t`Text` },
  { value: 'app', label: t`App` },
] as const;

const effects = [
  { value: 'block', label: t`Block` },
  { value: 'collect', label: t`Only collect` },
] as const;

const hintOf = {
  block: t`It is not kept, and no other device shows it.`,
  collect: t`It stays in the list, and no other device shows a message for it.`,
} as const;

const kindsWithChannel = [{ value: 'channel', label: t`Kind` }, ...kinds] as const;

const patternField = {
  text: {
    label: t`Text to block`,
    placeholder: t`Part of a title or message`,
    hint: t`Upper and lower case do not matter.`,
  },
  app: {
    label: t`App to block`,
    placeholder: 'com.example.app',
    hint: t`Open one of its notifications to block it without typing.`,
  },
} as const;

function ChosenChannel({ name, appName }: { readonly name: string; readonly appName: string }) {
  return (
    <YStack gap="$1">
      <Text fontWeight="600">{name}</Text>
      <Text fontSize="$2" color="$textMuted">
        {t`Only this kind of notification from ${appName}. Its others still come.`}
      </Text>
    </YStack>
  );
}

function firstKindOf(payload: SheetProps<'notification-rule-sheet'>['payload']): RuleKind {
  if (!payload) return 'text';
  return payload.channel ? 'channel' : 'app';
}

export function NotificationRuleSheet({ payload }: SheetProps<'notification-rule-sheet'>) {
  const channel = payload?.channel;
  const [kind, setKind] = useState(() => firstKindOf(payload));
  const [pattern, setPattern] = useState(payload?.pattern ?? '');
  const [deviceId, setDeviceId] = useState(everyDevice);
  const [effect, setEffect] = useState<keyof typeof hintOf>('block');
  const { devices } = useTailnetDevices();
  const { mutateAsync } = useCreateRule();
  const form = useSheetForm({
    sheetId,
    fields: ['pattern', 'deviceId'],
    failed: t`Rule not added`,
  });
  const text = pattern.trim();
  const blocksALot = kind === 'text' && text.length > 0 && text.length < shortText;
  const field = patternField[kind === 'app' ? 'app' : 'text'];

  const chosen: NewRule =
    kind === 'channel' && channel
      ? { kind, pattern: channel.appId, channelId: channel.id, channelName: channel.name }
      : { kind, pattern: text };

  const submit = () => {
    if (!chosen.pattern) {
      form.report({ pattern: kind === 'app' ? t`Enter the id of an app.` : t`Enter a text.` });
      return;
    }
    void form.save(async () => {
      await mutateAsync({
        ...chosen,
        ...(deviceId ? { deviceId } : {}),
        ...(effect === 'collect' ? { onlyCollects: true } : {}),
      });
      return { title: t`Rule added`, message: t`It applies to new notifications.` };
    });
  };

  return (
    <BottomSheet id={sheetId} title={t`Add a block rule`}>
      <ChoiceGroup
        label={t`What to block`}
        choices={channel ? kindsWithChannel : kinds}
        selected={kind}
        disabled={form.busy}
        onSelect={(value) => {
          setKind(value);
          form.forget('pattern');
        }}
      />
      {kind === 'channel' && channel ? (
        <ChosenChannel name={channel.name || channel.id} appName={channel.appName} />
      ) : (
        <TextField
          label={field.label}
          placeholder={field.placeholder}
          hint={blocksALot ? t`A short text can block more than you want.` : field.hint}
          error={form.problems.pattern}
          value={pattern}
          maxLength={200}
          onChangeText={(value) => {
            setPattern(value);
            form.forget('pattern');
          }}
          onSubmitEditing={submit}
          returnKeyType="done"
          autoCorrect={false}
          autoCapitalize="none"
        />
      )}
      <ChoiceGroup
        label={t`Where`}
        choices={[
          { value: everyDevice, label: t`Every device` },
          ...deviceChoices(devices, { chosen: [] }),
        ]}
        selected={deviceId}
        disabled={form.busy}
        error={form.problems.deviceId}
        onSelect={(value) => {
          setDeviceId(value);
          form.forget('deviceId');
        }}
      />
      <ChoiceGroup
        label={t`What happens to it`}
        hint={hintOf[effect]}
        choices={effects}
        selected={effect}
        disabled={form.busy}
        onSelect={setEffect}
      />
      <FormButtons
        submitLabel={t`Add`}
        icon="add"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={submit}
      />
    </BottomSheet>
  );
}
