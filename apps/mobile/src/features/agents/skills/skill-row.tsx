import { t } from '@lingui/core/macro';
import type { AgentSkill } from '@tsynapse/api';
import { Badge, SwitchRow, Text, withoutPicture } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { memo } from 'react';
import { XStack } from 'tamagui';

import { switchState } from '@/changes/switch-state';
import { formatBytes } from '@/features/files/file-facts';

import type { ShownSkill } from './skill-queries';
import { reasonOf } from './skill-words';

const mostLines = 3;

function Marks({ skill }: { readonly skill: AgentSkill }) {
  const size = formatBytes(skill.sizeBytes);
  return (
    <XStack flexWrap="wrap" items="center" gap="$2" pt="$1">
      <Text fontSize="$1" color="$textMuted">
        {skill.partial ? t`More than ${size}` : size}
      </Text>
      {skill.scripts ? <Badge tone="warning">{t`Has scripts`}</Badge> : null}
      {skill.hooks ? <Badge>{t`Has hooks`}</Badge> : null}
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
      <LinedRow flexDirection="column" items="stretch" minH="$row" gap="$0.5" bg="$surface">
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
      icon={withoutPicture('a list of skills, all the same')}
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
