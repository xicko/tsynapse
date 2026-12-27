import type { ChoosingProps } from './pick';
import { TwelveMonths } from './twelve-months';

export function ChooseMonth({ label, value, request, onChange }: ChoosingProps) {
  return (
    <TwelveMonths
      label={label}
      value={value}
      earliest={request.earliest}
      latest={request.latest}
      onChange={onChange}
    />
  );
}
