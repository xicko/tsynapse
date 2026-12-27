import { readDateSpan } from '@tsynapse/ui/dates/date-span-field';

import { textIn, type AddressPart, type ShownAddress } from '@/components/keep-in-address';

import {
  noFilter,
  periods,
  platforms,
  type NamedPeriod,
  type NotificationFilter,
  type Period,
} from './notification-filter';

function known<Value extends string>(
  choices: readonly { readonly value: Value }[],
  wanted: string | undefined,
): Value | undefined {
  return choices.find(({ value }) => value === wanted)?.value;
}

function periodIn(wanted = ''): Period {
  return known<NamedPeriod>(periods, wanted) ?? readDateSpan(wanted) ?? noFilter.period;
}

function textOfPeriod(period: Period): string | undefined {
  if (typeof period === 'object') return `${period.first}/${period.last}`;
  return period === noFilter.period ? undefined : period;
}

export function filterFromAddress(shown: ShownAddress): NotificationFilter {
  const appId = textIn(shown, 'app');
  return {
    search: textIn(shown, 'q') ?? '',
    platform: known(platforms, textIn(shown, 'os')),
    deviceIds: (textIn(shown, 'device') ?? '').split(',').filter(Boolean),
    app: appId ? { id: appId, name: textIn(shown, 'appName') ?? appId } : undefined,
    period: periodIn(textIn(shown, 'time')),
    onlyOpen: textIn(shown, 'still') === 'open',
  };
}

export function addressOfFilter({
  search,
  platform,
  deviceIds,
  app,
  period,
  onlyOpen,
}: NotificationFilter): AddressPart {
  return {
    q: search || undefined,
    os: platform,
    device: deviceIds.join(',') || undefined,
    app: app?.id,
    appName: app?.name,
    time: textOfPeriod(period),
    still: onlyOpen ? 'open' : undefined,
  };
}
