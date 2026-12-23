import { ChoiceGroup } from '@tsynapse/ui';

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

export function HistoryTime({ days, waits, onChange }: HistoryTimeProps) {
  const choices = [...new Set([...offered, days])]
    .sort((left, right) => (left || forEver) - (right || forEver))
    .map((value) => ({ value, label: nameOf(value) }));
  const explanation =
    days === 0
      ? 'Nothing goes by itself. You can delete a session in its details.'
      : 'It is counted from the last change of a session. The title, the folder and the result stay for a year, and a session that you keep stays whole.';
  return (
    <ChoiceGroup
      label="How long the output of agents is kept"
      hint={waits ? 'Waits for the hub' : explanation}
      choices={choices}
      selected={days}
      onSelect={(chosen) => {
        if (chosen !== days) onChange(chosen);
      }}
    />
  );
}
