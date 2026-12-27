import { t } from '@lingui/core/macro';
import { EmptyState, Reveal, Text } from '@tsynapse/ui';
import { useCallback, useRef } from 'react';
import { YStack } from 'tamagui';

import { FeedRows } from '@/queries/feed-rows';
import type { FeedScroller } from '@/queries/feed-rows-props';
import { groupedRows, GroupedRowView, type GroupedRow } from '@/queries/grouped-list';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { useChooseSkills, type ShownSkill, type ShownSkills } from './skill-queries';
import { SkillRow } from './skill-row';
import { countWords, roomWords } from './skill-words';

type Row = GroupedRow<ShownSkill> | { readonly key: 'summary' };

const summary = { key: 'summary' } as const;
const still: readonly number[] = [];
const nothing = () => undefined;

function Summary({ skills }: { readonly skills: ShownSkills }) {
  const hasHooks = skills.items.some(({ hooks, leftOut }) => hooks && !leftOut);
  return (
    <YStack px="$1" pb="$4" gap="$1">
      <Text aria-live="polite" fontSize="$3" fontWeight="600">
        {countWords(skills)}
      </Text>
      <Text fontSize="$2" color="$textMuted">
        {roomWords(skills)}
      </Text>
      <Text fontSize="$2" color="$textMuted">
        {[
          t`A change counts from the next start of an agent.`,
          hasHooks && t`Codex does not run the hooks of a skill.`,
        ]
          .filter(Boolean)
          .join(' ')}
      </Text>
      <Reveal open={!skills.complete} inGap="$1">
        <Text fontSize="$2" color="$textMuted">
          {t`Codex gets only the skills that you see here.`}
        </Text>
      </Reveal>
    </YStack>
  );
}

function isFound({ id, name, about = '' }: ShownSkill, search: string): boolean {
  return [id, name, about].some((text) => text.toLowerCase().includes(search));
}

function rowsOf({ items }: ShownSkills, search: string): readonly Row[] {
  const found = search ? items.filter((skill) => isFound(skill, search)) : items;
  const groups = groupedRows(
    [
      { items: found.filter(({ leftOut }) => !leftOut) },
      { label: t`Codex does not get these`, items: found.filter(({ leftOut }) => leftOut) },
    ],
    ({ id }) => `skill:${id}`,
  );
  return search ? groups : [summary, ...groups];
}

type SkillListProps = {
  readonly nodeId: string;
  readonly skills: ShownSkills;
  readonly search: string;
  readonly refetch: () => Promise<unknown>;
};

export function SkillList({ nodeId, skills, search, refetch }: SkillListProps) {
  const list = useRef<FeedScroller>(null);
  const { refreshing, refresh } = useManualRefresh(refetch);
  const { mutate } = useChooseSkills();
  const choose = useCallback(
    (id: string, enabled: boolean) => mutate({ nodeId, enabled: { [id]: enabled } }),
    [mutate, nodeId],
  );
  return (
    <FeedRows<Row>
      list={list}
      rows={rowsOf(skills, search.toLowerCase()).map((row) => ({ key: row.key, row }))}
      renderRow={({ row }) =>
        row.key === 'summary' ? (
          <Summary skills={skills} />
        ) : (
          <GroupedRowView
            row={row as GroupedRow<ShownSkill>}
            renderItem={(skill) => <SkillRow skill={skill} onChoose={choose} />}
          />
        )
      }
      headings={still}
      upwards={false}
      gap={0}
      column="text"
      empty={
        <EmptyState title={t`No skill found`} message={t`No skill here has "${search}" in it.`} />
      }
      footer={<></>}
      followScroll={nothing}
      onEndReached={undefined}
      refreshing={refreshing}
      refresh={refresh}
    />
  );
}
