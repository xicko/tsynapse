import { ChoiceGroup, confirm } from '@tsynapse/ui';

const offered = [30, 90, 365, 0] as const;
const forEver = Number.MAX_SAFE_INTEGER;

type HistoryTimeProps = {
  readonly days: number;
  readonly waits: boolean;
  readonly onChange: (days: number) => void;
};

function nameOf(days: number): string {
  if (days === 0) return 'For ever';
  return days === 365 ? '1 year' : `${days} days`;
}

const lengthOf = (days: number) => days || forEver;

function agrees(days: number): Promise<boolean> {
  return confirm({
    title: `Delete output older than ${nameOf(days)}?`,
    message: 'It goes within an hour and does not come back. A session that you keep stays whole.',
    confirmLabel: 'Delete',
    destroys: true,
  });
}

export function HistoryTime({ days, waits, onChange }: HistoryTimeProps) {
  const choices = [...new Set([...offered, days])]
    .sort((left, right) => lengthOf(left) - lengthOf(right))
    .map((value) => ({ value, label: nameOf(value) }));
  const explanation =
    days === 0
      ? 'Nothing goes by itself. You can delete a session in its details.'
      : 'It is counted from the last change of a session. The title, the folder and the result stay for a year, and a session that you keep stays whole.';
  const choose = async (chosen: number) => {
    if (chosen === days) return;
    if (lengthOf(chosen) < lengthOf(days) && !(await agrees(chosen))) return;
    onChange(chosen);
  };
  return (
    <ChoiceGroup
      label="How long the output of agents is kept"
      hint={waits ? 'Waits for the hub' : explanation}
      choices={choices}
      selected={days}
      onSelect={(chosen) => void choose(chosen)}
    />
  );
}
