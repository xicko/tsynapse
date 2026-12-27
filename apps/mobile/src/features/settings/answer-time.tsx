import { ChoiceGroup } from '@tsynapse/ui';

const offered = [10, 60, 8 * 60, 24 * 60] as const;

type AnswerTimeProps = {
  readonly minutes: number;
  readonly waits: boolean;
  readonly onChange: (minutes: number) => void;
};

function nameOf(minutes: number): string {
  if (minutes % 60) return `${minutes} minutes`;
  return minutes === 60 ? '1 hour' : `${minutes / 60} hours`;
}

export function AnswerTime({ minutes, waits, onChange }: AnswerTimeProps) {
  const choices = [...new Set([...offered, minutes])]
    .sort((left, right) => left - right)
    .map((value) => ({ value, label: nameOf(value) }));
  return (
    <ChoiceGroup
      label="Without an answer, stop the agent after"
      hint={waits ? 'Waits for the hub' : undefined}
      choices={choices}
      selected={minutes}
      onSelect={(chosen) => {
        if (chosen !== minutes) onChange(chosen);
      }}
    />
  );
}
