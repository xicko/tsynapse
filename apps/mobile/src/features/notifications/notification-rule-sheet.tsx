import { Plus } from '@tamagui/lucide-icons';
import { BottomSheet, ChoiceGroup, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { deviceChoices } from './device-choices';
import { useCreateRule, type NewRule } from './rules-queries';

const sheetId = 'notification-rule-sheet';
const everyDevice = '';
const shortText = 4;

type RuleKind = NewRule['kind'];

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'notification-rule-sheet': SheetDefinition<{
      payload: { readonly kind: RuleKind; readonly pattern: string } | undefined;
    }>;
  }
}

const kinds = [
  { value: 'text', label: 'Text' },
  { value: 'app', label: 'App' },
] as const;

const patternField = {
  text: {
    label: 'Text to block',
    placeholder: 'Part of a title or message',
    hint: 'Blocks notifications that contain this text. Upper and lower case do not matter.',
  },
  app: {
    label: 'App to block',
    placeholder: 'com.example.app',
    hint: 'The id of the app. Open one of its notifications to block it without typing.',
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
    failed: 'Rule not added',
  });
  const text = pattern.trim();
  const blocksALot = kind === 'text' && text.length > 0 && text.length < shortText;
  const field = patternField[kind];

  const submit = () => {
    if (!text) {
      form.report({ pattern: kind === 'app' ? 'Enter the id of an app.' : 'Enter a text.' });
      return;
    }
    void form.save(async () => {
      await mutateAsync({ kind, pattern: text, ...(deviceId ? { deviceId } : {}) });
      return { title: 'Rule added', message: 'It applies to new notifications.' };
    });
  };

  return (
    <BottomSheet id={sheetId} title="Add a block rule">
      <SheetScroll>
        <ChoiceGroup
          label="What to block"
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
          hint={blocksALot ? 'A short text can block more than you want.' : field.hint}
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
          label="Where"
          choices={[
            { value: everyDevice, label: 'Every device' },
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
      </SheetScroll>
      <FormButtons
        submitLabel="Add"
        busyLabel="Adding…"
        icon={Plus}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={submit}
      />
    </BottomSheet>
  );
}
