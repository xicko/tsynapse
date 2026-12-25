import type { AgentHandOverRule } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, ChoiceGroup } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetProps } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';

import { effortsFor, fittingEffort } from '../efforts';
import { policies, providerName, type ApprovalPolicy } from '../names';
import { EffortChoice } from '../start/effort-choice';
import { ModelChoice } from '../start/model-choice';
import { useProviders } from '../use-providers';

import { useChangeRule } from './hand-over-queries';
import { handOverSheetId } from './open-hand-over';

type Most = ApprovalPolicy | '';

const mostChoices: readonly { readonly value: Most; readonly label: string }[] = [
  { value: '', label: 'The same as the session' },
  ...policies.map(({ value, title }) => ({ value, label: title })),
];

function HandOverForm({ rule }: { readonly rule: AgentHandOverRule }) {
  const { data } = useProviders();
  const provider = data?.items.find(({ name }) => name === rule.target);
  const [model, setModel] = useState(rule.model ?? '');
  const [effort, setEffort] = useState(rule.effort ?? '');
  const [most, setMost] = useState<Most>(rule.approvalPolicy ?? '');
  const change = useChangeRule(rule.provider);
  const form = useSheetForm({ sheetId: handOverSheetId, fields: [], failed: 'Could not save' });
  const efforts = provider ? effortsFor(provider, model) : [];
  const fitting = fittingEffort(effort, efforts);

  const save = () =>
    form.save(async () => {
      await change.mutateAsync({
        target: rule.target,
        enabled: rule.enabled,
        ...(model ? { model } : {}),
        ...(fitting ? { effort: fitting } : {}),
        ...(most ? { approvalPolicy: most } : {}),
      });
      return undefined;
    });

  return (
    <>
      <SheetScroll>
        <YStack gap="$5">
          <ModelChoice models={provider?.models ?? []} model={model} onChange={setModel} />
          <EffortChoice efforts={efforts} effort={fitting} inGap="$5" onChange={setEffort} />
          <ChoiceGroup
            label="What it may do at most"
            choices={mostChoices}
            selected={most}
            onSelect={setMost}
            hint="It can never do more than the session that stopped."
          />
        </YStack>
      </SheetScroll>
      <FormButtons
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={() => void save()}
      />
    </>
  );
}

export function HandOverSheet({ payload }: SheetProps<'hand-over-sheet'>) {
  return (
    <BottomSheet
      id={handOverSheetId}
      title={payload ? `How ${providerName(payload.rule.target)} works` : ''}
    >
      {payload ? <HandOverForm rule={payload.rule} /> : null}
    </BottomSheet>
  );
}
