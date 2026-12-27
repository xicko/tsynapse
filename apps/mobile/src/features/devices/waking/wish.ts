import { plural, t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { inOneLine, namesOf } from '../names';
import { wakeResultOf } from '../wake-result';

const minute = 60_000;
export const wishLasts = 5 * minute;
export const settlesWithin = minute;

export type Wish = {
  readonly since: number;
  readonly about: string;
  readonly ids: readonly string[];
  readonly earlier: Readonly<Record<string, string>>;
  readonly arrivedAt?: number;
};

export type Seen = {
  readonly now: number;
  readonly about: string;
  readonly here: boolean;
  readonly devices: readonly Device[];
  readonly isReady: (deviceId: string) => boolean;
  readonly missing: string;
  readonly hindrance?: string | undefined;
};

export type Ending = { readonly ids: readonly string[] } & (
  { readonly tone: 'hint' | 'problem'; readonly text: string } | { readonly tone: 'late' }
);

export type Verdict =
  | { readonly does: 'wait' | 'arrive' | 'go' | 'leave' }
  | { readonly does: 'stop'; readonly ending: Ending };

export function nameThem(ids: readonly string[], devices: readonly Device[]): string {
  return inOneLine(namesOf(ids, devices)) || t`The computer`;
}

function areOn(ids: readonly string[], devices: readonly Device[]): string {
  const names = nameThem(ids, devices);
  return plural({ count: ids.length }, { one: `${names} is on.`, other: `${names} are on.` });
}

function areOnInVain(ids: readonly string[], devices: readonly Device[]): string {
  const names = nameThem(ids, devices);
  return plural(
    { count: ids.length },
    {
      one: `${names} is on, but nothing started.`,
      other: `${names} are on, but nothing started.`,
    },
  );
}

export function makeWish(
  ids: readonly string[],
  { now, about, devices }: Pick<Seen, 'now' | 'about' | 'devices'>,
): Wish {
  const earlier = devices.flatMap(({ id, lastWake }) =>
    ids.includes(id) && lastWake?.finishedAt ? [[id, lastWake.startedAt] as const] : [],
  );
  return { since: now, about, ids, earlier: Object.fromEntries(earlier) };
}

function absentOf(
  { ids }: Pick<Wish, 'ids'>,
  { devices, isReady }: Pick<Seen, 'devices' | 'isReady'>,
): readonly Device[] {
  return devices.filter(({ id, online }) => ids.includes(id) && !online && !isReady(id));
}

export function judge(wish: Wish, seen: Seen): Verdict {
  const { now, about, here, devices, isReady, missing, hindrance } = seen;
  const { ids, since, earlier, arrivedAt } = wish;
  const stop = (tone: 'hint' | 'problem', text: string): Verdict => ({
    does: 'stop',
    ending: { ids, tone, text },
  });
  if (!here) return { does: 'leave' };
  if (about !== wish.about) {
    return stop('hint', t`You changed something, so nothing starts by itself. Press again.`);
  }
  if (now < since || now - since > wishLasts) {
    return { does: 'stop', ending: { tone: 'late', ids } };
  }
  if (ids.every(isReady)) {
    return hindrance ? stop('hint', `${areOnInVain(ids, devices)} ${hindrance}`) : { does: 'go' };
  }
  const absent = absentOf(wish, seen);
  for (const device of absent) {
    const result = wakeResultOf(device);
    if (result?.failed && device.lastWake?.startedAt !== earlier[device.id]) {
      return stop('problem', result.text);
    }
  }
  if (absent.length > 0) return { does: 'wait' };
  if (arrivedAt === undefined) return { does: 'arrive' };
  if (now - arrivedAt <= settlesWithin) return { does: 'wait' };
  const silent = ids.filter((id) => !isReady(id));
  return stop('problem', `${areOn(silent, devices)} ${missing}`);
}

export function lateText(ids: readonly string[], seen: Pick<Seen, 'devices' | 'isReady'>): string {
  const late = t`You asked a while ago, so nothing starts by itself. Press again.`;
  return absentOf({ ids }, seen).length > 0 ? late : `${areOn(ids, seen.devices)} ${late}`;
}

const unheard = t`No computer that is on shares its network, so the signal may not reach it.`;

export function progressOf(wish: Pick<Wish, 'ids'>, seen: Pick<Seen, 'devices' | 'isReady'>) {
  const absent = absentOf(wish, seen);
  if (absent.length === 0) {
    return [areOn(wish.ids, seen.devices), t`Waiting for tsynapse there.`].join(' ');
  }
  const names = nameThem(
    absent.map(({ id }) => id),
    seen.devices,
  );
  const isUnsure = absent.some(
    ({ lastWake }) => lastWake?.finishedAt === undefined && lastWake?.sure === false,
  );
  return [t`Waiting for ${names}. It can take up to 3 minutes.`, isUnsure ? unheard : '']
    .filter(Boolean)
    .join(' ');
}
