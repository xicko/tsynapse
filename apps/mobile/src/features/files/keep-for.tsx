import { ChoiceGroup } from '@tsynapse/ui';
import { Platform } from 'react-native';

const hour = 60 * 60;
const day = 24 * hour;

const choices = [
  { label: '1 hour', value: hour },
  { label: '1 day', value: day },
  { label: '3 days', value: 3 * day },
  { label: '1 week', value: 7 * day },
  { label: '30 days', value: 30 * day },
  { label: 'Never', value: undefined },
] as const;

export type KeepSeconds = number | undefined;

export const usualKeepSeconds: KeepSeconds = Platform.OS === 'web' ? undefined : 3 * day;

export function spanOf(wanted: number): string {
  const choice = choices.find(({ value }) => value === wanted);
  return choice?.label ?? `${Math.round(wanted / day)} days`;
}

type KeepForProps = {
  readonly label: string;
  readonly value: KeepSeconds;
  readonly onChange: (seconds: KeepSeconds) => void;
};

export function KeepFor({ label: question, value, onChange }: KeepForProps) {
  return <ChoiceGroup label={question} choices={choices} selected={value} onSelect={onChange} />;
}
