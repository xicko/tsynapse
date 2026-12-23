import { Folder, SquareTerminal } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform } from 'react-native';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useContentSize } from '@/navigation/layout-store';

import { likelySize } from './terminal-store';
import { useFolderCompletion, useOpenTerminal } from './terminals-queries';

const sheetId = 'terminal-folder-sheet';
const longestPath = 1000;
const shownFolders = 6;

const lastPart = (path: string) => path.split(/[\\/]/).at(-1) ?? '';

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

type SuggestionsProps = {
  readonly nodeId: string | undefined;
  readonly typed: string;
  readonly onPick: (folder: string) => void;
};

function Suggestions({ nodeId, typed, onPick }: SuggestionsProps) {
  const { data = [] } = useFolderCompletion(nodeId, typed);
  const start = typed.trim().toLowerCase();
  const others = data.filter(
    (folder) => folder !== typed && lastPart(folder.toLowerCase()).startsWith(lastPart(start)),
  );
  if (others.length === 0) return null;
  return (
    <Group>
      {others.slice(0, shownFolders).map((folder) => (
        <Row
          key={folder}
          title={folder}
          label={`Use ${folder}`}
          icon={Folder}
          trailing={null}
          onPress={() => onPick(folder)}
        />
      ))}
    </Group>
  );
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

  const submit = () => {
    if (!payload) return;
    if (directory.trim() === '') {
      form.report({ directory: 'Enter a folder.' });
      return;
    }
    void form.save(async () => {
      const { nodeId } = payload;
      const opened = await openTerminal({
        nodeId,
        directory: directory.trim(),
        ...likelySize(space),
      });
      payload.onOpened(opened.id);
      return undefined;
    });
  };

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
        <Suggestions
          nodeId={payload?.nodeId}
          typed={directory}
          onPick={(folder) => {
            setDirectory(`${folder}${folder.includes('\\') ? '\\' : '/'}`);
            form.forget('directory');
          }}
        />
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
