import { SquareTerminal } from '@tamagui/lucide-icons';
import { BottomSheet, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform } from 'react-native';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useContentSize } from '@/navigation/layout-store';

import { KnownFolders } from './known-folders';
import { likelySize } from './terminal-store';
import { useOpenTerminal } from './terminals-queries';

const sheetId = 'terminal-folder-sheet';
const longestPath = 1000;

type FolderRequest = {
  readonly nodeId: string;
  readonly computer: string;
  readonly onOpened: (terminalId: string) => void;
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'terminal-folder-sheet': SheetDefinition<{ payload: FolderRequest }>;
  }
}

export async function askForFolder(request: FolderRequest): Promise<void> {
  await SheetManager.show(sheetId, { payload: request });
}

export function TerminalFolderSheet({ payload }: SheetProps<'terminal-folder-sheet'>) {
  const [directory, setDirectory] = useState('');
  const space = useContentSize();
  const { mutateAsync: openTerminal } = useOpenTerminal();
  const form = useSheetForm({
    sheetId,
    fields: ['directory'],
    failed: 'Could not open the terminal',
  });

  const openIn = (folder: string) => {
    if (!payload) return;
    if (folder.trim() === '') {
      form.report({ directory: 'Enter a folder.' });
      return;
    }
    void form.save(async () => {
      const { nodeId } = payload;
      const wanted = { nodeId, directory: folder.trim(), ...likelySize(space) };
      const opened = await openTerminal(wanted).catch((cause: unknown) => {
        setDirectory(folder);
        throw cause;
      });
      payload.onOpened(opened.id);
      return undefined;
    });
  };
  const submit = () => openIn(directory);

  return (
    <BottomSheet id={sheetId} title="Open in a folder" subtitle={payload?.computer}>
      <SheetScroll>
        <TextField
          label="Folder"
          placeholder="~/projects"
          value={directory}
          error={form.problems.directory}
          maxLength={longestPath}
          autoCapitalize="none"
          autoCorrect={false}
          autoComplete="off"
          spellCheck={false}
          keyboardType={Platform.OS === 'android' ? 'visible-password' : 'default'}
          returnKeyType="go"
          onChangeText={(text) => {
            setDirectory(text);
            form.forget('directory');
          }}
          onSubmitEditing={submit}
        />
        {payload ? (
          <KnownFolders
            nodeId={payload.nodeId}
            typed={directory}
            busy={form.busy}
            onOpen={openIn}
            onPick={(folder) => {
              setDirectory(`${folder}${folder.includes('\\') ? '\\' : '/'}`);
              form.forget('directory');
            }}
          />
        ) : null}
      </SheetScroll>
      <FormButtons
        submitLabel="Open"
        busyLabel="Opening…"
        icon={SquareTerminal}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={submit}
      />
    </BottomSheet>
  );
}
