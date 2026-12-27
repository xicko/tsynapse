import type { Rule } from '@tsynapse/api';
import { Check, Zap } from '@tamagui/lucide-icons';
import { BottomSheet, Reveal, TextField } from '@tsynapse/ui';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { Text } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';

import {
  checkDraft,
  draftOf,
  mostPerHour,
  newDraft,
  ruleFields,
  type RuleApp,
  type RuleDraft,
  type RuleField,
} from './rule-draft';
import { ActionFields, TriggerFields } from './rule-fields';
import { useRuleTargets, wordsOf } from './rule-targets';
import { asName, inOneSentence, longestName } from './rule-words';
import { useChangeRule, useCreateRule } from './rules-queries';
import { SayRuleButton } from './say-rule-button';

const sheetId = 'rule-sheet';

type RuleFormProps = { readonly rule?: Rule; readonly app?: RuleApp };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'rule-sheet': SheetDefinition<{ payload: RuleFormProps | undefined }>;
  }
}

function RuleForm({ rule, app }: RuleFormProps) {
  const [before] = useState(() => (rule ? draftOf(rule) : newDraft(app)));
  const [draft, setDraft] = useState(before);
  const targets = useRuleTargets(before);
  const { mutateAsync: create } = useCreateRule();
  const { mutateAsync: change } = useChangeRule(rule?.id ?? '');
  const form = useSheetForm({
    sheetId,
    fields: ruleFields,
    failed: rule ? `${rule.name} was not changed` : 'The rule was not made',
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
      if (rule) return { title: `${(await change(checked.body)).name} saved` };
      const made = await create({ ...checked.body, enabled: true });
      return { title: 'The rule is on', message: made.name };
    });
  };

  const fields = { draft, targets, problems: form.problems, onChange: update };
  return (
    <BottomSheet id={sheetId} inWideWindow="wide" title={rule ? 'Edit rule' : 'New rule'}>
      <SheetScroll>
        {rule || app ? null : <SayRuleButton />}
        <TriggerFields {...fields} />
        <ActionFields {...fields} />
        <NumberField
          label="At most, in an hour"
          value={draft.perHour}
          least={1}
          most={mostPerHour}
          error={form.problems.mostPerHour}
          onChange={(perHour) => update({ perHour }, 'mostPerHour')}
        />
        <TextField
          label="Name (optional)"
          placeholder={unnamed || 'Coming home'}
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
      </SheetScroll>
      <FormButtons
        submitLabel={rule ? 'Save' : 'Turn on'}
        icon={rule ? Check : Zap}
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
