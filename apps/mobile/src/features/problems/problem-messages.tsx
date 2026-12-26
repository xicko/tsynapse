import { Group, Section, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useTellMissing } from '@/queries/missing-parts';

import { useMute, useProblems } from './problems-queries';

export function ProblemMessages() {
  const query = useProblems();
  const { kinds, unsaved, waits } = query;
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
            value={!muted}
            {...switchState(unsaved.has(kind), waits)}
            onChange={(told) => mute({ kind, label, muted: !told })}
          />
        ))}
      </Group>
    </Section>
  );
}
