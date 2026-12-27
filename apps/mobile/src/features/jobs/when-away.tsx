import { plural, t } from '@lingui/core/macro';
import { SelectField } from '@tsynapse/ui/fields/select-field';

import type { JobDraft } from './job-draft';

const waits = [0, 2, 12, 24, 168] as const;
const hoursPerDay = 24;

export const hoursInWords = (hours: number): string =>
  hours > hoursPerDay && hours % hoursPerDay === 0
    ? plural({ days: hours / hoursPerDay }, { one: '# day', other: '# days' })
    : t`${hours} h`;

function waitLabel(hours: number): string {
  const time = hoursInWords(hours);
  return hours === 0 ? t`Do not run it` : t`Wait up to ${time}`;
}

type WhenAwayProps = {
  readonly draft: Pick<JobDraft, 'waitHours'>;
  readonly onChange: (part: Pick<JobDraft, 'waitHours'>) => void;
};

export function WhenAway({ draft: { waitHours }, onChange }: WhenAwayProps) {
  const hours = [...new Set([...waits, waitHours])].sort((a, b) => a - b);
  return (
    <SelectField
      label={t`When the computer is offline`}
      value={`${waitHours}`}
      offers={hours.map((count) => ({ value: `${count}`, label: waitLabel(count) }))}
      onChange={(chosen) => onChange({ waitHours: Number(chosen) })}
    />
  );
}
