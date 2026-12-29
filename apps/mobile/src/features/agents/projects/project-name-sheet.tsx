import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';

import { BottomSheet, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { revealHidden } from '@/components/plain-text';
import { useSheetForm } from '@/components/use-sheet-form';

import { useChangeProject, useProject } from './project-queries';
import { longestName } from './project-words';

const sheetId = 'project-name-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'project-name-sheet': SheetDefinition<{ payload: { readonly projectId: string } }>;
  }
}

function NameForm({ project }: { readonly project: AgentProject }) {
  const [name, setName] = useState(project.name);
  const { mutateAsync } = useChangeProject(project.id);
  const form = useSheetForm({ sheetId, fields: ['name'], failed: t`The name was not saved` });
  const save = () =>
    void form.save(async () => {
      const saved = await mutateAsync({ name: name.trim() });
      return { title: t`Renamed`, message: revealHidden(saved.name) };
    });
  return (
    <>
      <TextField
        label={t`Name`}
        value={name}
        error={form.problems.name}
        maxLength={longestName}
        autoCapitalize="sentences"
        autoComplete="off"
        returnKeyType="done"
        onChangeText={(text) => {
          setName(text);
          form.forget('name');
        }}
        onSubmitEditing={save}
      />
      <FormButtons
        submitLabel={t`Save`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

function RenameSheet({ projectId }: { readonly projectId: string }) {
  const { data: project } = useProject(projectId);
  return (
    <BottomSheet
      id={sheetId}
      title={t`Rename the project`}
      subtitle={project && revealHidden(project.name)}
    >
      {project ? <NameForm project={project} /> : null}
    </BottomSheet>
  );
}

export function ProjectNameSheet({ payload }: SheetProps<'project-name-sheet'>) {
  return payload ? <RenameSheet projectId={payload.projectId} /> : null;
}
