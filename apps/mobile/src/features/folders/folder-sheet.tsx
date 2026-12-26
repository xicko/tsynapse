import type { Folder, FolderCheck, Node } from '@tsynapse/api';
import { Check, FolderPlus } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Group, Reveal, SwitchRow, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { Notice } from '@/features/agents/notice';
import { useNodes } from '@/features/nodes/nodes-queries';

import { FolderComputers, FolderPlaces } from './folder-computers';
import {
  comingTogether,
  draftFor,
  fewestAtFirst,
  joiningOf,
  longestName,
  stayingOf,
  type FolderDraft,
} from './folder-draft';
import { useFolderChecks, useFolders, useSaveFolder } from './folder-queries';
import { helpersOf, isLarge, namesOf } from './folder-text';

const sheetId = 'folder-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'folder-sheet': SheetDefinition<{ payload: { readonly folderId?: string } }>;
  }
}

type FormProps = {
  readonly folder: Folder | undefined;
  readonly folders: readonly Folder[];
  readonly nodes: readonly Node[];
};

const placesOf = (checks: readonly FolderCheck[]) =>
  checks.map(({ nodeId, path }) => `${nodeId} ${path}`).join('\n');

function whatHappens(names: readonly string[], isHeld: boolean): string {
  const there = `${namesOf(names)} ${names.length === 1 ? 'has' : 'have'} files there already.`;
  const after = isHeld
    ? 'They come into the folder and go to the other computers, too.'
    : 'Afterwards every computer has all of them.';
  return `${there} ${after} When two files with the same name differ, both stay, one of them with .sync-conflict- in its name.`;
}

function FolderForm({ folder, folders, nodes }: FormProps) {
  const helpers = helpersOf(nodes);
  const [draft, setDraft] = useState(() => draftFor(folder, folders, helpers));
  const [choosesPlaces, setChoosesPlaces] = useState(false);
  const [agreedTo, setAgreedTo] = useState('');
  const { mutateAsync } = useSaveFolder();
  const form = useSheetForm({
    sheetId,
    fields: ['name'],
    failed: folder ? `${folder.name} was not changed` : 'The folder is not kept equal',
  });

  const name = draft.name.trim();
  const nameOf = (id: string) => nodes.find((node) => node.id === id)?.displayName ?? id;
  const joining = joiningOf(draft, folder);
  const staying = stayingOf(draft, folder);
  const { data = [], error, refetch } = useFolderChecks(name, joining);
  const checks = data.filter(({ nodeId }) => joining.some((place) => place.nodeId === nodeId));
  const together = comingTogether(checks, staying);
  const large = checks.filter(isLarge);
  const joins = together.length > 0 && agreedTo === placesOf(together);
  const isShort = draft.chosen.length < (folder ? 1 : fewestAtFirst);
  const isRefused = checks.some(({ refusal }) => refusal);

  const change = (part: Partial<FolderDraft>) => setDraft((current) => ({ ...current, ...part }));
  const save = () =>
    void form.save(async () => {
      const body = { name, computers: [...staying, ...joining], join: joins };
      try {
        await mutateAsync({ folderId: folder?.id, body });
      } catch (problem) {
        void refetch();
        throw problem;
      }
      if (folder) return { title: `${name} was changed` };
      return {
        title: `${name} is kept equal`,
        message: 'It takes a moment until the computers found each other.',
      };
    });

  return (
    <>
      <SheetScroll>
        <TextField
          label="Name"
          value={draft.name}
          error={form.problems.name}
          maxLength={longestName}
          autoCapitalize="sentences"
          autoComplete="off"
          onChangeText={(text) => {
            change({ name: text });
            form.forget('name');
          }}
        />
        <FolderComputers
          helpers={helpers}
          folder={folder}
          draft={draft}
          checks={checks}
          onChange={change}
        />
        <Reveal open={isShort} inGap="$4">
          <Text fontSize="$2" color="$textMuted">
            {folder ? 'Choose at least one computer.' : 'Choose at least two computers.'}
          </Text>
        </Reveal>
        <Reveal open={error !== null && joining.length > 0} inGap="$4">
          <Text fontSize="$2" color="$dangerText">
            The places could not be looked at. The hub does that again before anything begins.
          </Text>
        </Reveal>
        <Reveal open={large.length > 0} inGap="$4">
          <Notice
            title="That is a lot of files"
            message={`Every computer holds all of it, and ${namesOf(large.map(({ nodeId }) => nameOf(nodeId)))} has more than 1 GB or 10,000 files there. The first time takes long. This works best for small folders.`}
          />
        </Reveal>
        <Reveal open={together.length > 0} inGap="$4">
          <Group>
            <SwitchRow
              label="Bring the files together"
              hint={whatHappens(
                together.map(({ nodeId }) => nameOf(nodeId)),
                staying.length > 0,
              )}
              value={joins}
              onChange={(on) => setAgreedTo(on ? placesOf(together) : '')}
            />
          </Group>
        </Reveal>
        <Reveal open={joining.length > 0} inGap="$4">
          {choosesPlaces ? (
            <FolderPlaces
              helpers={helpers}
              joining={joining.map(({ nodeId }) => nodeId)}
              draft={draft}
              checks={checks}
              onChange={change}
            />
          ) : (
            <Button look="outline" self="flex-start" onPress={() => setChoosesPlaces(true)}>
              Choose other places
            </Button>
          )}
        </Reveal>
        <Text fontSize="$2">
          This is not a backup: when you delete a file on one computer, it is deleted on all of
          them.
        </Text>
      </SheetScroll>
      <FormButtons
        submitLabel={folder ? 'Save' : 'Keep equal'}
        busyLabel={folder ? 'Saving…' : 'Beginning…'}
        icon={folder ? Check : FolderPlus}
        busy={form.busy}
        disabled={name === '' || isShort || isRefused || (together.length > 0 && !joins)}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

export function FolderSheet({ payload }: SheetProps<'folder-sheet'>) {
  const { data: folders } = useFolders();
  const { data: nodes } = useNodes();
  const folder = folders?.find(({ id }) => id === payload?.folderId);
  const isGone = payload?.folderId !== undefined && folders !== undefined && !folder;
  return (
    <BottomSheet
      id={sheetId}
      inWideWindow="wide"
      title={folder ? `Change ${folder.name}` : 'Keep a folder equal'}
    >
      {isGone ? <Text>This folder is not kept equal any more.</Text> : null}
      {folders && nodes && !isGone ? (
        <FolderForm folder={folder} folders={folders} nodes={nodes} />
      ) : null}
    </BottomSheet>
  );
}
