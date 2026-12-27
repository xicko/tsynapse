import { t } from '@lingui/core/macro';
import type { AgentBranch, Node } from '@tsynapse/api';
import { Problem, Reveal, Text, TextField } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { useTellMissing } from '@/queries/missing-parts';

import { whoIsOlder } from '../changes/change-queries';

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
        {t`The new branch begins from`}
      </Text>
      <ChoiceList
        label={t`Branch that the worktree of ${folder} begins from`}
        choices={findBranches(branches, typed, chosen).map((name) => ({
          value: name,
          label: revealHidden(name),
          code: true,
        }))}
        selected={chosen}
        onSelect={onChange}
      />
      {isThere ? null : (
        <Problem px="$2" tone="warning">
          {t`The branch ${chosen} is not there any more. Pick another one.`}
        </Problem>
      )}
      {hasMoreBranches(branches) ? (
        <TextField
          label={t`Find another branch`}
          placeholder={t`A part of its name`}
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
  const query = useAgentBranches(nodeId, folder);
  const { data } = query;
  useTellMissing(query, t`branches`, !whoIsOlder(query.error));
  const branches = data?.items ?? [];
  const first = firstBranch(branches);
  return (
    <Reveal open={data !== undefined || branch !== undefined}>
      <YStack pl="$4">
        {data?.obstacle ? (
          <Text pl="$5" pr="$2" pb="$2" fontSize="$2" color="$textMuted">
            {whyNoWorktree(data.obstacle)}
          </Text>
        ) : null}
        {branch !== undefined || first !== undefined ? (
          <Checkbox
            label={t`In a worktree of its own`}
            explanation={t`On a new branch, without files that are not committed, such as .env.`}
            value={branch !== undefined}
            onChange={(wanted) => onChange(wanted ? first : undefined)}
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
