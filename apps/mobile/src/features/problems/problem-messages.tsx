import { Group, Section, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useTellMissing } from '@/queries/missing-parts';

import { pictureOf } from './problem-pictures';
import { useMute, useProblems } from './problems-queries';

export function ProblemMessages() {
  const { query, kinds, unsaved, waits } = useProblems();
  useTellMissing(query, 'what sends a message');
  const mute = useMute();
  if (kinds.length === 0) return null;
  return (
    <Section label="Send me a message when">
      <Group>
        {kinds.map(({ kind, label, muted }) => (
          <SwitchRow
            key={kind}
            label={label}
            icon={pictureOf(kind)}
            value={!muted}
            {...switchState(unsaved.has(kind), waits)}
            onChange={(told) => mute({ kind, label, muted: !told })}
          />
        ))}
      </Group>
    </Section>
  );
}
