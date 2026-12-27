import { plural, t } from '@lingui/core/macro';
import { ChoiceGroup, confirm } from '@tsynapse/ui';

const offered = [30, 90, 365, 0] as const;
const forEver = Number.MAX_SAFE_INTEGER;

type HistoryTimeProps = {
  readonly days: number;
  readonly waits: boolean;
  readonly onChange: (days: number) => void;
};

function nameOf(days: number): string {
  if (days === 0) return t`Never`;
  return days === 365 ? t`1 year` : plural(days, { one: '# day', other: '# days' });
}

const lengthOf = (days: number) => days || forEver;

function agrees(days: number): Promise<boolean> {
  const age = nameOf(days);
  return confirm({
    title: t`Delete output older than ${age}?`,
    message: t`It is deleted within an hour, and this cannot be undone. A session that you keep stays whole.`,
    confirmLabel: t`Delete`,
    icon: 'delete',
    because: 'lost',
  });
}

export function HistoryTime({ days, waits, onChange }: HistoryTimeProps) {
  const choices = [...new Set([...offered, days])]
    .sort((left, right) => lengthOf(left) - lengthOf(right))
    .map((value) => ({ value, label: nameOf(value) }));
  const whatStays = days === 0 ? undefined : t`The title and the result stay for a year.`;
  const choose = async (chosen: number) => {
    if (chosen === days) return;
    if (lengthOf(chosen) < lengthOf(days) && !(await agrees(chosen))) return;
    onChange(chosen);
  };
  return (
    <ChoiceGroup
      label={t`Delete the output of agents after`}
      hint={waits ? t`Waits for the hub` : whatStays}
      choices={choices}
      selected={days}
      onSelect={(chosen) => void choose(chosen)}
    />
  );
}
