import { t } from '@lingui/core/macro';
import type { Rule } from '@tsynapse/api';

import { BottomSheet, Reveal, Text, TextField } from '@tsynapse/ui';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { ActionFields } from './action-fields';
import {
  checkDraft,
  draftOf,
  mostPerHour,
  newDraft,
  ruleFields,
  type RuleDraft,
  type RuleField,
} from './rule-draft';
import { useRuleTargets, wordsOf } from './rule-targets';
import type { RuleStart } from './rule-start';
import { asName, inOneSentence, longestName } from './rule-words';
import { useChangeRule, useCreateRule } from './rules-queries';
import { SayRuleButton } from './say-rule-button';
import { TriggerFields } from './trigger-fields';

const sheetId = 'rule-sheet';

type RuleFormProps = { readonly rule?: Rule; readonly start?: RuleStart };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'rule-sheet': SheetDefinition<{ payload: RuleFormProps | undefined }>;
  }
}

function RuleForm({ rule, start }: RuleFormProps) {
  const [before] = useState(() => (rule ? draftOf(rule) : newDraft(start)));
  const [draft, setDraft] = useState(before);
  const targets = useRuleTargets(before);
  const { mutateAsync: create } = useCreateRule();
  const { mutateAsync: change } = useChangeRule(rule?.id ?? '');
  const form = useSheetForm({
    sheetId,
    fields: ruleFields,
    failed: rule ? t`${{ name: rule.name }} was not changed` : t`The rule was not made`,
  });
  const update = (part: Partial<RuleDraft>, ...fields: readonly RuleField[]) => {
    setDraft((current) => ({ ...current, ...part }));
    form.forget(...fields);
  };

  const { happens, does } = wordsOf(draft, targets);
  const sentence = happens && does.length > 0 ? inOneSentence(happens, does) : undefined;
  const unnamed = sentence ? asName(sentence) : (rule?.name ?? '');

  const save = () => {
    const checked = checkDraft(draft, unnamed);
    if ('problems' in checked) {
      form.report(checked.problems);
      return;
    }
    void form.save(async () => {
      if (rule) {
        const { name } = await change(checked.body);
        return { title: t`${name} saved` };
      }
      const made = await create({ ...checked.body, enabled: true });
      return { title: t`The rule is on`, message: made.name };
    });
  };

  const fields = { draft, targets, problems: form.problems, onChange: update };
  return (
    <BottomSheet id={sheetId} inWideWindow="wide" title={rule ? t`Edit rule` : t`New rule`}>
      {rule || start ? null : <SayRuleButton />}
      <TriggerFields {...fields} />
      <ActionFields {...fields} />
      <NumberField
        label={t`At most, in an hour`}
        value={draft.perHour}
        least={1}
        most={mostPerHour}
        error={form.problems.mostPerHour}
        onChange={(perHour) => update({ perHour }, 'mostPerHour')}
      />
      <TextField
        label={t`Name (optional)`}
        placeholder={unnamed || t`Coming home`}
        value={draft.name}
        error={form.problems.name}
        maxLength={longestName}
        autoCapitalize="sentences"
        autoComplete="off"
        onChangeText={(name) => update({ name }, 'name')}
      />
      <Reveal open={sentence !== undefined} follows inGap="$4">
        <Text role="status" color="$textMuted">
          {sentence}
        </Text>
      </Reveal>
      <FormButtons
        submitLabel={rule ? t`Save` : t`Turn on`}
        icon={rule ? 'agree' : 'rule'}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </BottomSheet>
  );
}

export function RuleSheet({ payload }: SheetProps<'rule-sheet'>) {
  return <RuleForm {...payload} />;
}
