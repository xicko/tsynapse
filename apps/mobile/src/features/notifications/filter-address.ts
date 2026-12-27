import { momentSpanText } from '@tsynapse/ui/dates/moment-span-field';

import { textIn, type AddressPart, type ShownAddress } from '@/components/keep-in-address';

import { platforms, type NotificationFilter } from './notification-filter';
import { rangeIn } from './time-range';

function known<Value extends string>(
  choices: readonly { readonly value: Value }[],
  wanted: string | undefined,
): Value | undefined {
  return choices.find(({ value }) => value === wanted)?.value;
}

export function filterFromAddress(shown: ShownAddress, now: number): NotificationFilter {
  const appId = textIn(shown, 'app');
  return {
    search: textIn(shown, 'q') ?? '',
    platform: known(platforms, textIn(shown, 'os')),
    deviceIds: (textIn(shown, 'device') ?? '').split(',').filter(Boolean),
    app: appId ? { id: appId, name: textIn(shown, 'appName') ?? appId } : undefined,
    time: rangeIn(textIn(shown, 'time') ?? '', now),
    onlyOpen: textIn(shown, 'still') === 'open',
  };
}

export function addressOfFilter({
  search,
  platform,
  deviceIds,
  app,
  time,
  onlyOpen,
}: NotificationFilter): AddressPart {
  return {
    q: search || undefined,
    os: platform,
    device: deviceIds.join(',') || undefined,
    app: app?.id,
    appName: app?.name,
    time: momentSpanText(time) || undefined,
    still: onlyOpen ? 'open' : undefined,
  };
}
