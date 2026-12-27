import { t } from '@lingui/core/macro';
import { Group, Section, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useTellMissing } from '@/queries/missing-parts';

import { useMute, useProblems } from './problems-queries';
import { topicOf } from './problem-topics';

export function ProblemMessages() {
  const { query, kinds, unsaved, waits } = useProblems();
  useTellMissing(query, t`what sends a message`);
  const mute = useMute();
  if (kinds.length === 0) return null;
  return (
    <Section label={t`Messages about`}>
      <Group>
        {kinds.map(({ kind, label, muted }) => {
          const { title, icon, hint } = topicOf(kind, label);
          return (
            <SwitchRow
              key={kind}
              label={title}
              icon={icon}
              hint={hint}
              value={!muted}
              {...switchState(unsaved.has(kind), waits)}
              onChange={(told) => mute({ kind, label: title, muted: !told })}
            />
          );
        })}
      </Group>
    </Section>
  );
}
