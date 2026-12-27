import { Clock } from '../clock';
import type { ChoosingProps } from './pick';

export function ChooseHour({ label, value, onChange }: ChoosingProps) {
  return <Clock wholeHours label={label} value={value} onChange={onChange} />;
}

export function ChooseTime({ label, value, onChange }: ChoosingProps) {
  return <Clock label={label} value={value} onChange={onChange} />;
}
