import { HoursAndMinutes } from './hours-and-minutes';
import type { ChoosingProps } from './pick';

export function ChooseHour({ label, value, onChange }: ChoosingProps) {
  return <HoursAndMinutes wholeHours label={label} value={value} onChange={onChange} />;
}

export function ChooseTime({ label, value, onChange }: ChoosingProps) {
  return <HoursAndMinutes label={label} value={value} onChange={onChange} />;
}
