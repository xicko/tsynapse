import { t } from '@lingui/core/macro';
import { ChoiceGroup } from '@tsynapse/ui';

import type { WhenOff } from './later-draft';

const waits = [2, 12, 24] as const;

type WhenOffChoiceProps = {
  readonly whenOff: WhenOff;
  readonly onChange: (whenOff: WhenOff) => void;
};

export function WhenOffChoice({ whenOff, onChange }: WhenOffChoiceProps) {
  const own = whenOff === 'skip' ? [] : [Number(whenOff)];
  const hours = [...new Set([...waits, ...own])].sort((a, b) => a - b);
  return (
    <ChoiceGroup<WhenOff>
      label={t`When the computer is off, or another agent works in the folder`}
      choices={[
        ...hours.map((count) => ({
          value: `${count}` as const,
          label: t`Wait up to ${count} h`,
        })),
        { value: 'skip', label: t`Skip it when the computer is off` },
      ]}
      selected={whenOff}
      onSelect={onChange}
    />
  );
}
