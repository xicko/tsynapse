import { t } from '@lingui/core/macro';
import type {
  AgentAccountLimit,
  AgentLimitDays,
  AgentProject,
  AgentTokenDays,
} from '@tsynapse/api';
import type { Line } from '@tsynapse/ui/content/line-chart';

import { revealHidden } from '@/components/plain-text';

import { usedOf } from '../tokens/token-words';

const together = t`All agents`;
const mostProjects = 4;
const minutesOfADay = 24 * 60;

function lineOf(name: string, days: readonly string[], valueOn: (day: string) => number): Line {
  return { name, points: days.map((day) => ({ at: Date.parse(day), value: valueOn(day) })) };
}

function sumBy<Item>(
  items: readonly Item[],
  keyOf: (item: Item) => string,
  valueOf: (item: Item) => number,
): ReadonlyMap<string, number> {
  const sums = new Map<string, number>();
  for (const item of items) {
    sums.set(keyOf(item), (sums.get(keyOf(item)) ?? 0) + valueOf(item));
  }
  return sums;
}

const tokensOn = ({ items }: Pick<AgentTokenDays, 'items'>) =>
  sumBy(
    items,
    ({ day }) => day,
    ({ tokens }) => usedOf(tokens),
  );

export function linesOfProject({ days, items }: AgentTokenDays, projectId: string): Line[] {
  const used = tokensOn({ items: items.filter((item) => item.projectId === projectId) });
  return used.size > 0 ? [lineOf(t`Tokens`, days, (day) => used.get(day) ?? 0)] : [];
}

export function linesOfProjects(
  { days, items }: AgentTokenDays,
  projects: readonly Pick<AgentProject, 'id' | 'name'>[],
): Line[] {
  if (items.length === 0) return [];
  const all = tokensOn({ items });
  const perProject = sumBy(
    items,
    ({ projectId = '' }) => projectId,
    ({ tokens }) => usedOf(tokens),
  );
  const largest = projects
    .filter(({ id }) => perProject.has(id))
    .sort((one, other) => (perProject.get(other.id) ?? 0) - (perProject.get(one.id) ?? 0))
    .slice(0, mostProjects);
  return [
    lineOf(together, days, (day) => all.get(day) ?? 0),
    ...(perProject.size > 1 ? largest : []).flatMap(({ id, name }) =>
      linesOfProject({ days, items }, id).map((line) => ({ ...line, name: revealHidden(name) })),
    ),
  ];
}

type Limit = Pick<AgentAccountLimit, 'name' | 'windowMinutes'>;

export const lastsForDays = ({ windowMinutes = 0 }: Limit): boolean =>
  windowMinutes >= minutesOfADay;

export function linesOfLimits(
  { days, items }: AgentLimitDays,
  accountId: string,
  limits: readonly Limit[],
): Line[] {
  const own = items.filter((item) => item.accountId === accountId);
  return limits.filter(lastsForDays).flatMap(({ name }) => {
    const used = new Map(own.filter((item) => item.name === name).map((item) => [item.day, item]));
    const first = days.findIndex((day) => used.has(day));
    if (first < 0) return [];
    return [lineOf(revealHidden(name), days.slice(first), (day) => used.get(day)?.points ?? 0)];
  });
}
