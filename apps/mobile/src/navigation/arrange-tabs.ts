import type { Tab } from './tabs';

export const touchTarget = 44;
export const roomyGap = 24;
export const tightGap = 8;

const alwaysShown: Tab['name'] = 'agents';
const fewestItems = 3;

type Named = { readonly name: string };

type Space = {
  readonly width: number;
  readonly labelWidth: number;
};

export type Arrangement<Item> = {
  readonly shown: readonly Item[];
  readonly behindMore: readonly Item[];
  readonly roomy: boolean;
};

function countThatFits({ width, labelWidth }: Space, gap: number): number {
  const openTab = Math.max(touchTarget, labelWidth);
  return 1 + Math.floor((width - openTab) / (touchTarget + gap));
}

function giveLastPlace<Item extends Named>(shown: readonly Item[], tab: Item | undefined) {
  if (tab === undefined || shown.includes(tab)) return shown;
  const place = shown.findLastIndex(({ name }) => name !== alwaysShown);
  return shown.map((other, index) => (index === place ? tab : other));
}

export function arrangeTabs<Item extends Named>(
  tabs: readonly Item[],
  openName: string | undefined,
  space: Space,
): Arrangement<Item> {
  const roomy = tabs.length <= countThatFits(space, roomyGap);
  const items = Math.max(fewestItems, countThatFits(space, tightGap));
  if (roomy || tabs.length <= items) return { shown: tabs, behindMore: [], roomy };

  const find = (wanted: string | undefined) => tabs.find(({ name }) => name === wanted);
  const usual = giveLastPlace(tabs.slice(0, items - 1), find(alwaysShown));
  const shown = giveLastPlace(usual, find(openName));
  return { shown, behindMore: tabs.filter((tab) => !shown.includes(tab)), roomy };
}
