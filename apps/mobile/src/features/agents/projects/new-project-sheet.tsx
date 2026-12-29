import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { BottomSheet, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { revealHidden } from '@/components/plain-text';
import { useSheetForm } from '@/components/use-sheet-form';
import { hubTooOld } from '@/hub/needs-update';

import { useOrganizeSession } from '../organize/organize-queries';
import { useSession } from '../sessions/session-queries';

import { longestName } from './project-words';
import { useUndoMove } from './use-undo-move';

const sheetId = 'new-project-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'new-project-sheet': SheetDefinition<{ payload: { readonly sessionId: string } }>;
  }
}

function NewProjectForm({ session }: { readonly session: AgentSession }) {
  const [typed, setTyped] = useState(() => revealHidden(session.title).slice(0, longestName));
  const { mutateAsync } = useOrganizeSession(session);
  const undo = useUndoMove(session);
  const form = useSheetForm({
    sheetId,
    fields: ['name', 'newProject'],
    failed: t`The project was not made`,
  });
  const { name: missing, newProject: refused } = form.problems;
  const name = typed.trim();
  const save = () => {
    if (name === '') {
      form.report({ name: t`Give it a name.` });
      return;
    }
    void form.save(async () => {
      await mutateAsync({ newProject: name });
      return {
        title: t`Project made`,
        message: t`This session is the manager of ${name} now.`,
        action: undo(),
      };
    });
  };
  return (
    <>
      <TextField
        label={t`Name`}
        value={typed}
        error={missing ?? (refused && hubTooOld)}
        maxLength={longestName}
        autoCapitalize="sentences"
        autoComplete="off"
        returnKeyType="done"
        onChangeText={(text) => {
          setTyped(text);
          form.forget('name', 'newProject');
        }}
        onSubmitEditing={save}
      />
      <FormButtons
        submitLabel={t`Make the project`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

function NewProject({ sessionId }: { readonly sessionId: string }) {
  const { data: session } = useSession(sessionId);
  return (
    <BottomSheet
      id={sheetId}
      title={t`New project`}
      subtitle={t`This session moves there as its manager`}
    >
      {session ? <NewProjectForm session={session} /> : null}
    </BottomSheet>
  );
}

export function NewProjectSheet({ payload }: SheetProps<'new-project-sheet'>) {
  return payload ? <NewProject sessionId={payload.sessionId} /> : null;
}
