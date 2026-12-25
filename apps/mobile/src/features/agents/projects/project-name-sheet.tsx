import type { AgentProject } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { revealHidden } from '../text/plain-text';

import { useChangeProject, useProject } from './project-queries';

const sheetId = 'project-name-sheet';
const longestName = 200;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'project-name-sheet': SheetDefinition<{ payload: { readonly projectId: string } }>;
  }
}

function NameForm({ project }: { readonly project: AgentProject }) {
  const [name, setName] = useState(project.name);
  const { mutateAsync } = useChangeProject(project.id);
  const form = useSheetForm({ sheetId, fields: ['name'], failed: 'The name was not saved' });
  const save = () =>
    void form.save(async () => {
      const saved = await mutateAsync({ name: name.trim() });
      return { title: 'Renamed', message: revealHidden(saved.name) };
    });
  return (
    <>
      <TextField
        label="Name"
        hint="Without a name it is called like its folder or repository."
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
        submitLabel="Save"
        busyLabel="Saving…"
        icon={Check}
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
      title="Rename the project"
      subtitle={project && revealHidden(project.name)}
    >
      {project ? <NameForm project={project} /> : null}
    </BottomSheet>
  );
}

export function ProjectNameSheet({ payload }: SheetProps<'project-name-sheet'>) {
  return payload ? <RenameSheet projectId={payload.projectId} /> : null;
}
