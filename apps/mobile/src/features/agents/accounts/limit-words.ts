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
const session = '5 hours';

type Told<Item> = { readonly [Key in keyof Item]: Item[Key] };

export type LimitShown = {
  readonly name: string;
  readonly percent: number | undefined;
  readonly used: string;
  readonly note: string;
};

export function limitShown(limit: Told<AgentAccountLimit>, now: number): LimitShown {
  const { used, resetsAt } = limit;
  const name = revealHidden(limit.name);
  if (resetsAt && Date.parse(resetsAt) <= now) {
    return {
      name,
      percent: undefined,
      used: 'Not known',
      note: `Started again ${clockTime(resetsAt, now)}, not read since`,
    };
  }
  const percent = used >= full ? full : Math.min(full - 1, Math.round(used));
  return {
    name,
    percent,
    used:
      percent === full ? 'Used up' : used > 0 && percent === 0 ? '<1% used' : `${percent}% used`,
    note: resetsAt
      ? `Starts again ${comingTime(resetsAt, now)}, ${timeUntil(resetsAt, now)}`
      : 'It did not say when it starts again',
  };
}

export const lacksShortLimit = ({ limits }: Pick<AgentAccount, 'limits'>) =>
  limits.length > 0 && !limits.some(({ name }) => name === session);

export function ageShown(measuredAt: string, now: number) {
  const isOld = now - Date.parse(measuredAt) > freshFor;
  const ago = timeAgo(measuredAt, now);
  return { isOld, text: isOld ? `Old values, read ${ago}` : `Read ${ago}` };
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

export function creditsShown(credits: Told<AgentAccountCredits>, now: number): string {
  const { used, limit, balance, unlimited, unit, resetsAt } = credits;
  const hasBegunAgain = resetsAt !== undefined && Date.parse(resetsAt) <= now;
  if (hasBegunAgain) return 'Beyond the limits: started again, not read since';
  const said =
    used !== undefined && limit !== undefined
      ? `${amount(used, unit)} of ${amount(limit, unit)} used`
      : used !== undefined
        ? `${amount(used, unit)} used`
        : balance !== undefined
          ? `${amount(balance, unit)} left`
          : 'on';
  const end = resetsAt ? `, starts again ${comingTime(resetsAt, now)}` : '';
  return `Beyond the limits: ${said}${unlimited ? ', without a limit' : ''}${end}`;
}

export function whyWithout(place: Pick<AgentAccountPlace, 'provider' | 'state' | 'problem'>) {
  const name = providerName(place.provider);
  switch (place.state) {
    case 'logged_out':
      return `Nobody is logged in to ${name} there. Start it once on that computer and log in.`;
    case 'without_limits':
      return 'No subscription, so no limits.';
    case 'read':
    case 'unreadable':
      return `The limits could not be read: ${revealHidden(place.problem ?? 'it did not say why')}.`;
  }
}

type Known = Pick<Node, 'id' | 'displayName' | 'connected'>;

export function placesShown(
  places: readonly AgentAccountPlace[],
  nodes: readonly Known[] | undefined,
) {
  if (!nodes) return places.length === 1 ? 'On 1 computer' : `On ${places.length} computers`;
  const names = places.map(({ nodeId }) => {
    const node = nodes.find(({ id }) => id === nodeId);
    if (!node) return 'a computer that is gone';
    return node.connected ? node.displayName : `${node.displayName} (not connected)`;
  });
  return `On ${names.join(', ')}`;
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
