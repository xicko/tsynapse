import { DaysCalendar } from '../days-calendar';
import type { ChoosingProps } from './pick';

export function ChooseDays({ label, value, request, onChange }: ChoosingProps) {
  return (
    <DaysCalendar
      takesFocus
      label={label}
      value={value?.split(',') ?? []}
      earliest={request.earliest}
      latest={request.latest}
      onChange={(days) => onChange(days.length > 0 ? days.join(',') : undefined)}
    />
  );
}
