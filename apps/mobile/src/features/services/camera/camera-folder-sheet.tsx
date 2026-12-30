import { t } from '@lingui/core/macro';
import { BottomSheet, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { folderFrom } from './camera-folder';

const sheetId = 'camera-folder-sheet';

type FolderChoice = {
  readonly folder: string;
  readonly onChoose: (folder: string) => void;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'camera-folder-sheet': SheetDefinition<{ payload: FolderChoice }>;
  }
}

function FolderForm({ folder: before, onChoose }: FolderChoice) {
  const [typed, setTyped] = useState(before);
  const form = useSheetForm({ sheetId, fields: ['folder'], failed: t`The folder was not saved` });
  const save = () => {
    const folder = folderFrom(typed);
    if (!folder) {
      form.report({ folder: t`Enter names with one / between them.` });
      return;
    }
    if (folder !== before) onChoose(folder);
    form.cancel();
  };
  return (
    <>
      <TextField
        label={t`Folder`}
        value={typed}
        error={form.problems.folder}
        hint={t`Inside the folder for received files. Folders for the year and the month come by themselves.`}
        autoCapitalize="none"
        autoComplete="off"
        autoCorrect={false}
        returnKeyType="done"
        onChangeText={(text) => {
          setTyped(text);
          form.forget('folder');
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

export function CameraFolderSheet({ payload }: SheetProps<'camera-folder-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Folder on the computer`}>
      {payload ? <FolderForm {...payload} /> : null}
    </BottomSheet>
  );
}
