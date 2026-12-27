import { t } from '@lingui/core/macro';
import { BottomSheet, ChoiceGroup, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';

import { deviceChoices } from './device-choices';
import { useCreateRule, type NewRule } from './rules-queries';

const sheetId = 'notification-rule-sheet';
const everyDevice = '';
const shortText = 4;

type RuleKind = NewRule['kind'];

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'notification-rule-sheet': SheetDefinition<{
      payload: { readonly kind: RuleKind; readonly pattern: string } | undefined;
    }>;
  }
}

const kinds = [
  { value: 'text', label: t`Text` },
  { value: 'app', label: t`App` },
] as const;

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

export function NotificationRuleSheet({ payload }: SheetProps<'notification-rule-sheet'>) {
  const [kind, setKind] = useState<RuleKind>(payload?.kind ?? 'text');
  const [pattern, setPattern] = useState(payload?.pattern ?? '');
  const [deviceId, setDeviceId] = useState(everyDevice);
  const { devices } = useTailnetDevices();
  const { mutateAsync } = useCreateRule();
  const form = useSheetForm({
    sheetId,
    fields: ['pattern', 'deviceId'],
    failed: t`Rule not added`,
  });
  const text = pattern.trim();
  const blocksALot = kind === 'text' && text.length > 0 && text.length < shortText;
  const field = patternField[kind];

  const submit = () => {
    if (!text) {
      form.report({ pattern: kind === 'app' ? t`Enter the id of an app.` : t`Enter a text.` });
      return;
    }
    void form.save(async () => {
      await mutateAsync({ kind, pattern: text, ...(deviceId ? { deviceId } : {}) });
      return { title: t`Rule added`, message: t`It applies to new notifications.` };
    });
  };

  return (
    <BottomSheet id={sheetId} title={t`Add a block rule`}>
      <ChoiceGroup
        label={t`What to block`}
        choices={kinds}
        selected={kind}
        disabled={form.busy}
        onSelect={(value) => {
          setKind(value);
          form.forget('pattern');
        }}
      />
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
