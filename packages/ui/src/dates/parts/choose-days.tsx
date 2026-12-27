import type { ChoosingProps } from './pick';
import { SeveralDays } from './several-days';

export function ChooseDays({ label, value, request, onChange }: ChoosingProps) {
  return (
    <SeveralDays
      takesFocus
      label={label}
      value={value?.split(',') ?? []}
      earliest={request.earliest}
      latest={request.latest}
      onChange={(days) => onChange(days.length > 0 ? days.join(',') : undefined)}
    />
  );
}
