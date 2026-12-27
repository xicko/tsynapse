import type { AgentSkill } from '@tsynapse/api';
import { Badge, SwitchRow } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { memo } from 'react';
import { Text, XStack } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { formatBytes } from '@/features/files/file-facts';

import type { ShownSkill } from './skill-queries';
import { reasonOf } from './skill-words';

const mostLines = 3;

function Marks({ skill }: { readonly skill: AgentSkill }) {
  return (
    <XStack flexWrap="wrap" items="center" gap="$2" pt="$1">
      <Text fontSize="$1" color="$textMuted">
        {`${skill.partial ? 'More than ' : ''}${formatBytes(skill.sizeBytes)}`}
      </Text>
      {skill.scripts ? <Badge tone="warning">Has scripts</Badge> : null}
      {skill.hooks ? <Badge>Has hooks</Badge> : null}
    </XStack>
  );
}

type SkillRowProps = {
  readonly skill: ShownSkill;
  readonly onChoose: (id: string, enabled: boolean) => void;
};

function sameSkill(one: SkillRowProps, other: SkillRowProps): boolean {
  if (one.onChoose !== other.onChoose) return false;
  const names = Object.keys({ ...one.skill, ...other.skill }) as (keyof ShownSkill)[];
  return names.every((name) => one.skill[name] === other.skill[name]);
}

export const SkillRow = memo(function SkillRow({ skill, onChoose }: SkillRowProps) {
  if (skill.leftOut) {
    return (
      <YStack
        px="$4"
        py="$2.5"
        minH="$row"
        gap="$0.5"
        borderTopWidth="$line.hairline"
        borderColor="$borderColor"
        bg="$surface"
      >
        <Text fontSize="$3" fontWeight="500">
          {skill.name}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {reasonOf(skill)}
        </Text>
      </LinedRow>
    );
  }
  const { hint, saving = false } = switchState(skill.unsaved, skill.waits);
  return (
    <SwitchRow
      label={skill.name}
      hint={[hint, skill.about].filter(Boolean).join('. ')}
      hintLines={mostLines}
      value={skill.enabled}
      saving={saving}
      onChange={(enabled) => onChoose(skill.id, enabled)}
    >
      <Marks skill={skill} />
    </SwitchRow>
  );
}, sameSkill);
