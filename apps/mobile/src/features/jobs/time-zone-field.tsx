import { t } from '@lingui/core/macro';
import { Combobox } from '@tsynapse/ui/fields/combobox';

import { timeZones } from './time-zones';

type TimeZoneFieldProps = {
  readonly value: string;
  readonly error: string | undefined;
  readonly onChange: (timeZone: string) => void;
};

export function TimeZoneField({ value, error, onChange }: TimeZoneFieldProps) {
  return (
    <Combobox
      label={t`Time zone`}
      searchLabel={t`City or country`}
      value={value || undefined}
      choices={timeZones}
      error={error}
      onChange={(zone) => onChange(zone ?? '')}
    />
  );
}
