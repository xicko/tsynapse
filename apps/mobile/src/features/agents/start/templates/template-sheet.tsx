import { t } from '@lingui/core/macro';
import type { AgentTemplate, AgentTemplateContent } from '@tsynapse/api';
import { BottomSheet, FieldNote, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { openSheet } from '@/sheets/open-sheet';

import { useSaveTemplate, useTemplates } from './template-queries';

const sheetId = 'template-sheet';
const longestName = 100;

type TemplateRequest = {
  readonly name: string;
  readonly content: Omit<AgentTemplateContent, 'name'>;
  readonly leavesOut: boolean;
  readonly onSaved: (template: AgentTemplate) => void;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'template-sheet': SheetDefinition<{ payload: TemplateRequest }>;
  }
}

export function openTemplate(request: TemplateRequest) {
  void openSheet(sheetId, request);
}

const alike = (one: string, other: string) => one.toLowerCase() === other.toLowerCase();

function TemplateForm({ name: before, content, leavesOut, onSaved }: TemplateRequest) {
  const [typed, setTyped] = useState(before);
  const { items } = useTemplates();
  const { mutateAsync } = useSaveTemplate();
  const form = useSheetForm({
    sheetId,
    fields: ['name'],
    failed: t`The template was not saved`,
  });
  const name = typed.trim();
  const replaced = items.find((template) => alike(template.name, name));

  const save = () => {
    if (name === '') {
      form.report({ name: t`Give it a name.` });
      return;
    }
    void form.save(async () => {
      const saved = await mutateAsync({ ...content, name });
      onSaved(saved);
      return { title: t`Template saved`, message: saved.name };
    });
  };

  return (
    <>
      <TextField
        label={t`Name`}
        value={typed}
        hint={
          replaced
            ? t`This replaces the template with the same name.`
            : t`Every device then offers it for a new session.`
        }
        error={form.problems.name}
        maxLength={longestName}
        autoCapitalize="sentences"
        autoComplete="off"
        returnKeyType="done"
        onChangeText={(text) => {
          setTyped(text);
          form.forget('name');
        }}
        onSubmitEditing={save}
      />
      <FieldNote
        hint={
          leavesOut
            ? t`Pictures, files, the allowance and the choice of the manager are not saved with it.`
            : undefined
        }
      />
      <FormButtons
        submitLabel={replaced ? t`Replace` : t`Save`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

export function TemplateSheet({ payload }: SheetProps<'template-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title={t`Save as template`}
      subtitle={t`The text, the folders and the choices for the agent`}
    >
      {payload ? <TemplateForm {...payload} /> : null}
    </BottomSheet>
  );
}
