import { Months } from '../months';
import type { ChoosingProps } from './pick';

export function ChooseMonth({ label, value, request, onChange }: ChoosingProps) {
  return (
    <Months
      label={label}
      value={value}
      earliest={request.earliest}
      latest={request.latest}
      onChange={onChange}
    />
  );
}
