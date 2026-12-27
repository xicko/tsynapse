import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Button, endGoesBelow, Text, textBeforeAnEnd, TextField } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { findFolders, isFullPath } from './find-folders';
import { useAgentFolders } from './folder-queries';

type FolderFinderProps = {
  readonly nodeId: Node['id'];
  readonly roots: readonly string[];
  readonly listed: readonly string[];
  readonly onAdd: (folder: string) => void;
};

function hintFor(pending: boolean, failed: boolean, found: number, typed: string) {
  if (pending) return t`Looking for folders…`;
  if (failed) return t`The folders did not load. Type the full path of one.`;
  if (found > 0 || isFullPath(typed)) return undefined;
  return typed.trim() === ''
    ? t`No other folder with a Git repository. Type the full path of one.`
    : t`No folder with this name. Type its full path to use it anyway.`;
}

export function FolderFinder({ nodeId, roots, listed, onAdd }: FolderFinderProps) {
  const [typed, setTyped] = useState('');
  const { data, isPending, isError } = useAgentFolders(nodeId);
  const found = findFolders(data?.items ?? [], typed, listed);
  const hint = hintFor(isPending, isError, found.length, typed);
  const add = (folder: string | undefined) => {
    if (!folder) return;
    onAdd(folder);
    setTyped('');
  };
  const submit = () => add(isFullPath(typed) ? typed.trim() : found[0]);
  return (
    <YStack gap="$1">
      <XStack {...endGoesBelow} columnGap="$2" items="flex-end">
        <YStack {...textBeforeAnEnd()}>
          <TextField
            label={t`Find another folder`}
            placeholder={
              roots[0] ? t`A name, or ${{ root: roots[0] }}/…` : t`A name or a full path`
            }
            value={typed}
            onChangeText={setTyped}
            onSubmitEditing={submit}
            autoCapitalize="none"
            autoCorrect={false}
            autoComplete="off"
            returnKeyType="done"
          />
        </YStack>
        {isFullPath(typed) ? <Button onPress={submit}>{t`Add`}</Button> : null}
      </XStack>
      {hint ? (
        <Text px="$2" fontSize="$2" color="$textMuted">
          {hint}
        </Text>
      ) : null}
      <YStack role="group" aria-label={t`Folders that were found`}>
        {found.map((folder) => (
          <Checkbox
            key={folder}
            code
            label={revealHidden(folder)}
            value={false}
            onChange={() => add(folder)}
          />
        ))}
      </YStack>
    </YStack>
  );
}
