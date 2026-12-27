import { SelectField } from '@tsynapse/ui/fields/select-field';

import type { JobDraft } from './job-draft';

const waits = [0, 2, 12, 24, 168] as const;
const hoursPerDay = 24;

export const hoursInWords = (hours: number): string =>
  hours > hoursPerDay && hours % hoursPerDay === 0 ? `${hours / hoursPerDay} days` : `${hours} h`;

const waitLabel = (hours: number): string =>
  hours === 0 ? 'Do not run it' : `Wait up to ${hoursInWords(hours)}`;

type WhenAwayProps = {
  readonly draft: Pick<JobDraft, 'waitHours'>;
  readonly onChange: (part: Pick<JobDraft, 'waitHours'>) => void;
};

export function WhenAway({ draft: { waitHours }, onChange }: WhenAwayProps) {
  const hours = [...new Set([...waits, waitHours])].sort((a, b) => a - b);
  return (
    <SelectField
      label="When the computer is away"
      value={`${waitHours}`}
      offers={hours.map((count) => ({ value: `${count}`, label: waitLabel(count) }))}
      onChange={(chosen) => onChange({ waitHours: Number(chosen) })}
    />
  );
}
