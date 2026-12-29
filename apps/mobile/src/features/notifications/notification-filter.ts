import { t } from '@lingui/core/macro';
import {
  momentSpanText,
  momentSpanWords,
  type MomentSpan,
} from '@tsynapse/ui/dates/moment-span-field';

import { boundsOf, dayAgo } from './time-range';

export const platforms = [
  { value: 'android', label: 'Android' },
  { value: 'windows', label: 'Windows' },
  { value: 'macos', label: 'macOS' },
  { value: 'linux', label: 'Linux' },
  { value: 'ios', label: 'iPhone' },
] as const;

export type Platform = (typeof platforms)[number]['value'];

export type NotificationApp = { readonly id: string; readonly name: string };

export type NotificationFilter = {
  readonly search: string;
  readonly platform: Platform | undefined;
  readonly deviceIds: readonly string[];
  readonly app: NotificationApp | undefined;
  readonly time: MomentSpan;
  readonly onlyOpen: boolean;
};

export const noFilter: NotificationFilter = {
  search: '',
  platform: undefined,
  deviceIds: [],
  app: undefined,
  time: {},
  onlyOpen: false,
};

export type FilterQuery = {
  readonly search?: string;
  readonly platform?: Platform;
  readonly deviceId?: readonly string[];
  readonly appId?: string;
  readonly since?: string;
  readonly until?: string;
  readonly open?: true;
};

export function filterQuery(filter: NotificationFilter): FilterQuery {
  const search = filter.search.trim();
  return {
    ...(search ? { search } : {}),
    ...(filter.platform ? { platform: filter.platform } : {}),
    ...(filter.deviceIds.length > 0 ? { deviceId: filter.deviceIds } : {}),
    ...(filter.app ? { appId: filter.app.id } : {}),
    ...boundsOf(filter.time),
    ...(filter.onlyOpen ? { open: true } : {}),
  };
}

export type ActiveFilter = {
  readonly key: string;
  readonly label: string;
  readonly deviceId?: string;
  readonly without: NotificationFilter;
};

function labelOf<Value>(
  choices: readonly { readonly value: Value; readonly label: string }[],
  value: Value,
): string {
  return choices.find((choice) => choice.value === value)?.label ?? String(value);
}

export function activeFilters(
  filter: NotificationFilter,
  deviceName: (deviceId: string) => string | undefined,
  now: number,
): readonly ActiveFilter[] {
  const { platform, deviceIds, app, time, onlyOpen } = filter;
  const active: ActiveFilter[] = [];
  const add = (
    key: string,
    label: string,
    change: Partial<NotificationFilter>,
    more: Pick<ActiveFilter, 'deviceId'> = {},
  ) => active.push({ key, label, ...more, without: { ...filter, ...change } });

  if (app) add('app', t`App: ${{ name: app.name }}`, { app: undefined });
  if (platform)
    add('platform', t`OS: ${{ name: labelOf(platforms, platform) }}`, { platform: undefined });
  for (const deviceId of deviceIds) {
    const others = deviceIds.filter((other) => other !== deviceId);
    const name = deviceName(deviceId) ?? deviceId;
    add(`device ${deviceId}`, t`Device: ${name}`, { deviceIds: others }, { deviceId });
  }
  if (momentSpanText(time)) {
    add('time', momentSpanWords(time, dayAgo(now, 0)), { time: {} });
  }
  if (onlyOpen) add('open', t`Still open`, { onlyOpen: false });
  return active;
}
