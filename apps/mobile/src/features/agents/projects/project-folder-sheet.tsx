import { t } from '@lingui/core/macro';
import { ApiError, type AgentProvider, type Node } from '@tsynapse/api';
import { BottomSheet, Group, Swap, SwitchRow, TextField } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { Segments } from '@tsynapse/ui/choices/segments';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { revealHidden } from '@/components/plain-text';
import { useSheetForm } from '@/components/use-sheet-form';
import { hubTooOld } from '@/hub/needs-update';
import type { Answer } from '@/hub/unwrap';
import { openSheet } from '@/sheets/open-sheet';

import { FolderFinder } from '../start/folder-finder';
import { useAgentFolders } from '../start/folder-queries';

import { newFolderPath } from './new-folder-path';
import { useMakeProject } from './project-queries';
import { longestName } from './project-words';

const sheetId = 'project-folder-sheet';

type ProjectRequest = {
  readonly node: Pick<Node, 'id' | 'displayName'>;
  readonly roots: Answer<AgentProvider>['directories'];
  readonly onMade: (directory: string) => void;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'project-folder-sheet': SheetDefinition<{ payload: ProjectRequest }>;
  }
}

const isFromOlderHub = (error: unknown) => error instanceof ApiError && error.status === 405;

export function openProjectFolder(request: ProjectRequest) {
  void openSheet(sheetId, request);
}

function ProjectForm({ node, roots, onMade }: ProjectRequest) {
  const [typedName, setTypedName] = useState('');
  const [isNew, setIsNew] = useState(true);
  const [typedFolder, setTypedFolder] = useState<string>();
  const [existing, setExisting] = useState<string>();
  const [repository, setRepository] = useState(true);
  const { data: known } = useAgentFolders(node.id);
  const { mutateAsync, error } = useMakeProject();
  const form = useSheetForm({
    sheetId,
    fields: ['name', 'directory'],
    failed: t`The project was not made`,
  });
  const name = typedName.trim();
  const isRepository = (root: string) => known?.items.some(({ path }) => path === root) ?? false;
  const roomy = roots.find((root) => !isRepository(root)) ?? roots[0];
  const folder = typedFolder ?? newFolderPath(roomy, name);
  const choose = (path: string | undefined) => {
    setExisting(path);
    form.forget('directory');
  };

  const save = () => {
    const directory = isNew ? folder.trim() : existing;
    if (name === '' || !directory) {
      form.report({
        ...(name === '' ? { name: t`Give it a name.` } : {}),
        ...(directory ? {} : { directory: t`Choose a folder.` }),
      });
      return;
    }
    void form.save(async () => {
      const made = await mutateAsync({
        name,
        nodeId: node.id,
        directory,
        ...(isNew ? { new: true, repository } : {}),
      });
      onMade(made.directory);
      return { title: t`Project made`, message: t`Its folder is chosen for this start.` };
    });
  };

  return (
    <>
      <YStack gap="$3">
        <TextField
          label={t`Name`}
          value={typedName}
          error={form.problems.name}
          maxLength={longestName}
          autoCapitalize="sentences"
          autoComplete="off"
          returnKeyType="done"
          onChangeText={(text) => {
            setTypedName(text);
            form.forget('name');
          }}
          onSubmitEditing={save}
        />
        <Segments
          label={t`Folder`}
          choices={[
            { value: 'new', label: t`New folder` },
            { value: 'existing', label: t`Existing folder` },
          ]}
          selected={isNew ? 'new' : 'existing'}
          onSelect={(value) => {
            setIsNew(value === 'new');
            form.forget('directory');
          }}
        />
        <Swap at={isNew ? 'new' : (existing ?? 'existing')}>
          {isNew ? (
            <YStack gap="$3">
              <TextField
                label={t`Path of the new folder`}
                value={folder}
                hint={roots.length > 1 ? t`Inside of ${{ roots: roots.join(', ') }}` : undefined}
                error={form.problems.directory}
                autoCapitalize="none"
                autoCorrect={false}
                autoComplete="off"
                returnKeyType="done"
                onChangeText={(text) => {
                  setTypedFolder(text);
                  form.forget('directory');
                }}
                onSubmitEditing={save}
              />
              <Group>
                <SwitchRow
                  label={t`Begin a Git repository`}
                  icon="branch"
                  hint={t`Workers can start after its first commit`}
                  value={repository}
                  onChange={setRepository}
                />
              </Group>
            </YStack>
          ) : existing ? (
            <Checkbox
              code
              label={revealHidden(existing)}
              value
              onChange={() => choose(undefined)}
            />
          ) : (
            <FolderFinder nodeId={node.id} roots={roots} listed={[]} onAdd={choose} />
          )}
        </Swap>
      </YStack>
      <FormButtons
        submitLabel={t`Make the project`}
        icon="agree"
        busy={form.busy}
        problem={
          isFromOlderHub(error)
            ? hubTooOld
            : (form.formProblem ?? (isNew ? undefined : form.problems.directory))
        }
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

export function ProjectFolderSheet({ payload }: SheetProps<'project-folder-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`New project`} subtitle={payload?.node.displayName}>
      {payload ? <ProjectForm {...payload} /> : null}
    </BottomSheet>
  );
}
