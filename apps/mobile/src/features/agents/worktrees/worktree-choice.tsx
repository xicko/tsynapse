import type { AgentBranch, Node } from '@tsynapse/api';
import { Reveal, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';

import { folderName } from '../names';
import { ChoiceRow } from '../start/choice-row';

import { findBranches, firstBranch, hasMoreBranches, whyNoWorktree } from './branches';
import { useAgentBranches } from './worktree-queries';

type BranchChoiceProps = {
  readonly folder: string;
  readonly branches: readonly AgentBranch[];
  readonly chosen: string;
  readonly onChange: (branch: string) => void;
};

function BranchChoice({ folder, branches, chosen, onChange }: BranchChoiceProps) {
  const [typed, setTyped] = useState('');
  const isThere = branches.some(({ name }) => name === chosen);
  return (
    <YStack pl="$4" gap="$2">
      <Text px="$2" pt="$2" fontSize="$2" color="$textMuted" aria-hidden>
        The new branch begins from
      </Text>
      <YStack role="radiogroup" aria-label={`Branch that the worktree of ${folder} begins from`}>
        {findBranches(branches, typed, chosen).map((name) => (
          <ChoiceRow
            key={name}
            kind="radio"
            code
            label={name}
            chosen={name === chosen}
            onPress={() => onChange(name)}
          />
        ))}
      </YStack>
      {isThere ? null : (
        <Text role="alert" px="$2" fontSize="$2" color="$warningText">
          {`The branch ${chosen} is not there any more. Pick another one.`}
        </Text>
      )}
      {hasMoreBranches(branches) ? (
        <TextField
          label="Find another branch"
          placeholder="A part of its name"
          value={typed}
          onChangeText={setTyped}
          autoCapitalize="none"
          autoCorrect={false}
          autoComplete="off"
        />
      ) : null}
    </YStack>
  );
}

type WorktreeChoiceProps = {
  readonly nodeId: Node['id'];
  readonly folder: string;
  readonly branch: string | undefined;
  readonly onChange: (branch: string | undefined) => void;
};

export function WorktreeChoice({ nodeId, folder, branch, onChange }: WorktreeChoiceProps) {
  const { data } = useAgentBranches(nodeId, folder);
  const branches = data?.items ?? [];
  const first = firstBranch(branches);
  return (
    <Reveal open={data !== undefined || branch !== undefined}>
      <YStack pl="$4">
        {data?.obstacle ? (
          <Text pl={24} pr="$2" pb="$2" fontSize="$2" color="$textMuted">
            {whyNoWorktree(data.obstacle)}
          </Text>
        ) : null}
        {branch !== undefined || first !== undefined ? (
          <ChoiceRow
            kind="checkbox"
            label="In a worktree of its own"
            explanation={`On a new branch, beside other work in ${folderName(folder)}. Files that are not committed, such as .env, are not in it.`}
            chosen={branch !== undefined}
            onPress={() => onChange(branch === undefined ? first : undefined)}
          />
        ) : null}
        <Reveal open={branch !== undefined && branches.length > 0}>
          {branch !== undefined && branches.length > 0 ? (
            <BranchChoice folder={folder} branches={branches} chosen={branch} onChange={onChange} />
          ) : null}
        </Reveal>
      </YStack>
    </Reveal>
  );
}
