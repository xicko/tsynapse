export const platforms = [
  { value: 'android', label: 'Android' },
  { value: 'windows', label: 'Windows' },
  { value: 'macos', label: 'macOS' },
  { value: 'linux', label: 'Linux' },
] as const;

export const periods = [
  { value: 'any', label: 'Any time' },
  { value: 'today', label: 'Today' },
  { value: 'yesterday', label: 'Yesterday' },
  { value: 'week', label: 'Past 7 days' },
] as const;

export type Platform = (typeof platforms)[number]['value'];
export type Period = (typeof periods)[number]['value'];

export type NotificationApp = { readonly id: string; readonly name: string };

export type NotificationFilter = {
  readonly search: string;
  readonly platform: Platform | undefined;
  readonly deviceIds: readonly string[];
  readonly app: NotificationApp | undefined;
  readonly period: Period;
  readonly onlyOpen: boolean;
};

export const noFilter: NotificationFilter = {
  search: '',
  platform: undefined,
  deviceIds: [],
  app: undefined,
  period: 'any',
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

function startOfDay(now: number, daysAgo: number): Date {
  const today = new Date(now);
  return new Date(today.getFullYear(), today.getMonth(), today.getDate() - daysAgo);
}

function periodBounds(period: Period, now: number): Pick<FilterQuery, 'since' | 'until'> {
  switch (period) {
    case 'any':
      return {};
    case 'today':
      return { since: startOfDay(now, 0).toISOString() };
    case 'yesterday':
      return {
        since: startOfDay(now, 1).toISOString(),
        until: new Date(startOfDay(now, 0).getTime() - 1).toISOString(),
      };
    case 'week':
      return { since: startOfDay(now, 7).toISOString() };
  }
}

export function filterQuery(filter: NotificationFilter, now: number): FilterQuery {
  const search = filter.search.trim();
  return {
    ...(search ? { search } : {}),
    ...(filter.platform ? { platform: filter.platform } : {}),
    ...(filter.deviceIds.length > 0 ? { deviceId: filter.deviceIds } : {}),
    ...(filter.app ? { appId: filter.app.id } : {}),
    ...periodBounds(filter.period, now),
    ...(filter.onlyOpen ? { open: true } : {}),
  };
}

export type ActiveFilter = {
  readonly key: string;
  readonly label: string;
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
): readonly ActiveFilter[] {
  const { platform, deviceIds, app, period, onlyOpen } = filter;
  const active: ActiveFilter[] = [];
  const add = (key: string, label: string, change: Partial<NotificationFilter>) =>
    active.push({ key, label, without: { ...filter, ...change } });

  if (app) add('app', `App: ${app.name}`, { app: undefined });
  if (platform) add('platform', `OS: ${labelOf(platforms, platform)}`, { platform: undefined });
  for (const deviceId of deviceIds) {
    add(`device ${deviceId}`, `Device: ${deviceName(deviceId) ?? deviceId}`, {
      deviceIds: deviceIds.filter((other) => other !== deviceId),
    });
  }
  if (period !== 'any') add('period', labelOf(periods, period), { period: 'any' });
  if (onlyOpen) add('open', 'Still open', { onlyOpen: false });
  return active;
}
