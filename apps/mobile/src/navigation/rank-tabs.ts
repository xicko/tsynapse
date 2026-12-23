import { tabs, type TabName } from './tabs';

export type Use = { readonly score: number; readonly at: number };
export type TabUse = Readonly<Partial<Record<TabName, Use>>>;

const halfLife = 7 * 24 * 60 * 60 * 1_000;
const clearly = 1.25;
const atLeastMore = 1;

const usual: readonly TabName[] = tabs.map(({ name }) => name);

export function scoreOf(use: Use | undefined, now: number): number {
  return use ? use.score * 0.5 ** (Math.max(0, now - use.at) / halfLife) : 0;
}

export function countOpening(use: TabUse, name: TabName, now: number): TabUse {
  return { ...use, [name]: { score: scoreOf(use[name], now) + 1, at: now } };
}

export function completeOrder(names: readonly TabName[]): readonly TabName[] {
  return [...new Set<TabName>(['devices', ...names, ...usual])];
}

export function rankTabs(before: readonly TabName[], use: TabUse, now: number): readonly TabName[] {
  const [first, ...others] = completeOrder(before);
  const passes = (name: TabName, ahead: TabName) =>
    scoreOf(use[name], now) > scoreOf(use[ahead], now) * clearly + atLeastMore;
  const ranked = others.reduce<readonly TabName[]>((order, name) => {
    const ahead = [...order];
    const behind: TabName[] = [];
    for (let last = ahead.at(-1); last && passes(name, last); last = ahead.at(-1)) {
      ahead.pop();
      behind.unshift(last);
    }
    return [...ahead, name, ...behind];
  }, []);
  return first ? [first, ...ranked] : ranked;
}

export function moveTab(order: readonly TabName[], name: TabName, by: -1 | 1): readonly TabName[] {
  const from = order.indexOf(name);
  const to = from + by;
  if (from < 1 || to < 1 || to >= order.length) return order;
  const without = order.filter((other) => other !== name);
  return [...without.slice(0, to), name, ...without.slice(to)];
}
