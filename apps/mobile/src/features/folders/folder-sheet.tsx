import { plural, t } from '@lingui/core/macro';
import type { Folder, FolderCheck, Node } from '@tsynapse/api';

import {
  BottomSheet,
  Button,
  Group,
  Problem,
  Reveal,
  SwitchRow,
  Text,
  TextField,
} from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { Notice } from '@/components/notice';
import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useNodes } from '@/features/nodes/nodes-queries';
import { inAList } from '@/sentences/in-a-list';

import { FolderComputers, FolderPlaces } from './folder-computers';
import {
  comingTogether,
  draftFor,
  fewestAtFirst,
  heldAs,
  joiningOf,
  longestName,
  stayingOf,
  type FolderDraft,
  type FolderToSync,
} from './folder-draft';
import { useFolderChecks, useFolders, useSaveFolder } from './folder-queries';
import { helpersOf, isLarge } from './folder-text';

const sheetId = 'folder-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'folder-sheet': SheetDefinition<{
      payload: { readonly folderId?: string; readonly from?: FolderToSync };
    }>;
  }
}

type FormProps = {
  readonly folder: Folder | undefined;
  readonly folders: readonly Folder[];
  readonly nodes: readonly Node[];
  readonly from: FolderToSync | undefined;
};

const placesOf = (checks: readonly FolderCheck[]) =>
  checks.map(({ nodeId, path }) => `${nodeId} ${path}`).join('\n');

function whatHappens(names: readonly string[], isHeld: boolean): string {
  const computers = inAList(names);
  const there = plural(
    { count: names.length },
    {
      one: `${computers} has files there already.`,
      other: `${computers} have files there already.`,
    },
  );
  const after = isHeld
    ? t`They go to the other computers, too.`
    : t`Afterwards every computer has all of them.`;
  return [there, after, t`Two different files with the same name both stay.`].join(' ');
}

function howLarge(names: readonly string[]): string {
  const computers = inAList(names);
  return plural(
    { count: names.length },
    {
      one: `${computers} has more than 1 GB or 10,000 files there. The first time takes long.`,
      other: `${computers} have more than 1 GB or 10,000 files there. The first time takes long.`,
    },
  );
}

function FolderForm({ folder, folders, nodes, from }: FormProps) {
  const helpers = helpersOf(nodes);
  const [draft, setDraft] = useState(() => draftFor(folder, folders, helpers, from));
  const [choosesPlaces, setChoosesPlaces] = useState(false);
  const [agreedTo, setAgreedTo] = useState('');
  const { mutateAsync } = useSaveFolder();
  const form = useSheetForm({
    sheetId,
    fields: ['name'],
    failed: folder ? t`${{ name: folder.name }} was not changed` : t`The folder is not synced`,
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
      if (folder) return { title: t`${name} was changed` };
      return {
        title: t`${name} is turned on`,
        message: t`It takes a moment until the computers found each other.`,
      };
    });

  return (
    <>
      <TextField
        label={t`Name`}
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
          {folder ? t`Choose at least one computer.` : t`Choose at least two computers.`}
        </Text>
      </Reveal>
      <Reveal open={error !== null && joining.length > 0} inGap="$4">
        <Problem
          lasts
        >{t`Could not check the places. The hub tries again before anything begins.`}</Problem>
      </Reveal>
      <Reveal open={large.length > 0} inGap="$4">
        <Notice
          title={t`That is a lot of files`}
          message={howLarge(large.map(({ nodeId }) => nameOf(nodeId)))}
        />
      </Reveal>
      <Reveal open={together.length > 0} inGap="$4">
        <Group>
          <SwitchRow
            label={t`Join the files`}
            icon="join"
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
          <Button
            look="outline"
            self="flex-start"
            onPress={() => setChoosesPlaces(true)}
          >{t`Choose other places`}</Button>
        )}
      </Reveal>
      <Text fontSize="$2">{t`A deletion on one computer deletes the file on all.`}</Text>
      <FormButtons
        submitLabel={folder ? t`Save` : t`Sync folder`}
        icon={folder ? 'agree' : 'addFolder'}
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
  const from = payload?.from;
  const folder = from ? heldAs(folders, from) : folders?.find(({ id }) => id === payload?.folderId);
  const isGone = payload?.folderId !== undefined && folders !== undefined && !folder;
  return (
    <BottomSheet
      id={sheetId}
      inWideWindow="wide"
      fillsPhone
      title={folder ? t`Change ${{ name: folder.name }}` : t`Sync a folder`}
    >
      {isGone ? <Text>{t`This folder is not synced any more.`}</Text> : null}
      {folders && nodes && !isGone ? (
        <FolderForm folder={folder} folders={folders} nodes={nodes} from={from} />
      ) : null}
    </BottomSheet>
  );
}
