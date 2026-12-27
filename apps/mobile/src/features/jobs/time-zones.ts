import { t } from '@lingui/core/macro';
import type { Listed } from '@tsynapse/ui/fields/combobox';

import { deviceTimeZone } from '@/time/format-time';

const utc = { value: 'UTC', label: 'UTC', detail: t`Without summer time` };

export async function timeZones(): Promise<readonly Listed[]> {
  const { default: zones } = await import('@vvo/tzdb/raw-time-zones.json');
  const own = deviceTimeZone();
  const here = { value: own, label: own, detail: t`The time zone of this device` };
  const others = zones
    .filter(({ name }) => name !== own)
    .map(({ name, countryName, alternativeName, mainCities, group, abbreviation }) => ({
      value: name,
      label: name,
      detail: `${countryName}, ${alternativeName}`,
      foundBy: [...mainCities, ...group, abbreviation].join(' '),
    }))
    .sort((one, other) => one.label.localeCompare(other.label));
  return own === utc.value ? [utc, ...others] : [here, utc, ...others];
}
