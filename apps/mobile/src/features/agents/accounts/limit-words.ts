import { plural, t } from '@lingui/core/macro';
import type {
  AgentAccount,
  AgentAccountCredits,
  AgentAccountLimit,
  AgentAccountPlace,
  Node,
} from '@tsynapse/api';

import { clockTime, comingTime, timeAgo, timeUntil } from '@/time/format-time';

import { providerName } from '../names';
import { revealHidden } from '../text/plain-text';

const full = 100;
const freshFor = 15 * 60_000;
const hour = 60;
const day = 24 * hour;
const sessionMinutes = 5 * hour;
const session = '5 hours';
const spans: Readonly<Record<string, string>> = { [session]: t`5 hours`, '7 days': t`7 days` };

type Told<Item> = { readonly [Key in keyof Item]: Item[Key] };

export type LimitShown = {
  readonly name: string;
  readonly percent: number | undefined;
  readonly used: string;
  readonly note: string;
};

type Limit = Pick<AgentAccountLimit, 'name' | 'windowMinutes'>;

function spanShown(minutes: number): string {
  const hours = Math.max(1, Math.round(minutes / hour));
  const days = (hours * hour) / day;
  return days > 1 && Number.isInteger(days)
    ? plural(days, { one: '# day', other: '# days' })
    : plural(hours, { one: '# hour', other: '# hours' });
}

export function limitName({ name, windowMinutes = 0 }: Limit): string {
  const [span = '', ...models] = revealHidden(name).split(', ');
  const told = windowMinutes > 0 ? spanShown(windowMinutes) : (spans[span] ?? span);
  return [told, ...models].join(', ');
}

export function limitShown(limit: Told<AgentAccountLimit>, now: number): LimitShown {
  const { used, resetsAt } = limit;
  const name = limitName(limit);
  if (resetsAt && Date.parse(resetsAt) <= now) {
    return {
      name,
      percent: undefined,
      used: t`Not known`,
      note: t`Started again ${{ clockTime: clockTime(resetsAt, now) }}, not read since`,
    };
  }
  const percent = used >= full ? full : Math.min(full - 1, Math.round(used));
  return {
    name,
    percent,
    used:
      percent === full ? t`Used up` : used > 0 && percent === 0 ? t`<1% used` : t`${percent}% used`,
    note: resetsAt
      ? t`Starts again ${{ comingTime: comingTime(resetsAt, now) }}, ${{ time: timeUntil(resetsAt, now) }}`
      : t`It did not say when it starts again`,
  };
}

export const lacksShortLimit = ({ limits }: Pick<AgentAccount, 'limits'>) =>
  limits.length > 0 &&
  !limits.some(({ name, windowMinutes }) => windowMinutes === sessionMinutes || name === session);

export function ageShown(measuredAt: string, now: number) {
  const isOld = now - Date.parse(measuredAt) > freshFor;
  const ago = timeAgo(measuredAt, now);
  return { isOld, text: isOld ? t`Old values, read ${ago}` : t`Read ${ago}` };
}

const plans: Readonly<Record<string, string>> = {
  free: 'Free',
  go: 'Go',
  plus: 'Plus',
  pro: 'Pro',
  team: 'Team',
  business: 'Business',
  enterprise: 'Enterprise',
  edu: 'Edu',
  unknown: '',
};

export function titleOf({ provider, plan = '' }: Pick<AgentAccount, 'provider' | 'plan'>): string {
  const said = provider === 'codex' ? (plans[plan] ?? plan) : plan;
  const name = providerName(provider);
  return [name, revealHidden(said).replace(/^Claude /, '')].filter(Boolean).join(' · ');
}

function amount(value: number, unit: string | undefined): string {
  if (unit && /^[A-Za-z]{3}$/.test(unit)) {
    try {
      const style = { style: 'currency', currency: unit.toUpperCase() } as const;
      return value.toLocaleString('en-US', style);
    } catch {
      return `${value} ${unit}`;
    }
  }
  const count = value.toLocaleString('en-US', { maximumFractionDigits: 2 });
  return [count, unit === 'credit' ? 'credits' : revealHidden(unit ?? '')]
    .filter(Boolean)
    .join(' ');
}

function creditsLeft({ used, limit, balance, unit }: Told<AgentAccountCredits>): string {
  const spent = used === undefined ? undefined : amount(used, unit);
  const most = limit === undefined ? undefined : amount(limit, unit);
  const rest = balance === undefined ? undefined : amount(balance, unit);
  if (spent && most) return t`${spent} of ${most} used`;
  if (spent) return t`${spent} used`;
  return rest ? t`${rest} left` : t`on`;
}

export function creditsShown(credits: Told<AgentAccountCredits>, now: number): string {
  const { unlimited, resetsAt } = credits;
  const hasBegunAgain = resetsAt !== undefined && Date.parse(resetsAt) <= now;
  if (hasBegunAgain) return t`Beyond the limits: started again, not read since`;
  const again = resetsAt && comingTime(resetsAt, now);
  const facts = [
    creditsLeft(credits),
    unlimited && t`without a limit`,
    again && t`starts again ${again}`,
  ]
    .filter(Boolean)
    .join(', ');
  return t`Beyond the limits: ${facts}`;
}

export function whyWithout(place: Pick<AgentAccountPlace, 'provider' | 'state' | 'problem'>) {
  const name = providerName(place.provider);
  switch (place.state) {
    case 'logged_out':
      return t`Nobody is logged in to ${name} there. Start it once on that computer and log in.`;
    case 'without_limits':
      return t`No subscription, so no limits.`;
    case 'read':
    case 'unreadable': {
      const reason = revealHidden(place.problem ?? '');
      return reason
        ? t`The limits could not be read: ${reason}.`
        : t`The limits could not be read: it did not say why.`;
    }
  }
}

type Known = Pick<Node, 'id' | 'displayName' | 'connected'>;

export function whyNot(place: AgentAccountPlace, nodes: readonly Known[] | undefined): string {
  const name = nodes?.find(({ id }) => id === place.nodeId)?.displayName ?? t`A computer`;
  return `${name}: ${whyWithout(place)}`;
}

export function placesShown(
  places: readonly AgentAccountPlace[],
  nodes: readonly Known[] | undefined,
) {
  if (!nodes) return plural(places.length, { one: 'On # computer', other: 'On # computers' });
  const names = places.map(({ nodeId }) => {
    const node = nodes.find(({ id }) => id === nodeId);
    if (!node) return t`a computer that is gone`;
    return node.connected
      ? node.displayName
      : t`${{ displayName: node.displayName }} (not connected)`;
  });
  return t`On ${{ names: names.join(', ') }}`;
}

export function notAsked(
  nodes: readonly Node[],
  places: readonly AgentAccountPlace[],
): readonly Node[] {
  const known = new Set(places.map(({ nodeId }) => nodeId));
  return nodes.filter(
    ({ id, connected, capabilities }) =>
      !connected && capabilities.includes('agent') && !known.has(id),
  );
}
