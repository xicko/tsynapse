import { Clock } from '../clock';
import type { ChoosingProps } from './pick';

export function ChooseTime({ label, value, onChange }: ChoosingProps) {
  return <Clock label={label} value={value} onChange={onChange} />;
}
