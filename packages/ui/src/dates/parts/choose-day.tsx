import { DayCalendar } from './day-calendar';
import type { ChoosingProps } from './pick';

export function ChooseDay({ label, value, request, onChange }: ChoosingProps) {
  return (
    <DayCalendar
      takesFocus
      label={label}
      value={value}
      earliest={request.earliest}
      latest={request.latest}
      onChange={onChange}
    />
  );
}
