export const touchTarget = 44;
export const widestPlace = 96;

type Named = { readonly name: string };

type Space = {
  readonly width: number;
  readonly labelWidth: (name: string) => number;
  readonly moreWidth: number;
};

export type Place<Item> = { readonly item: Item; readonly width: number };

export type Arrangement<Item> = {
  readonly places: readonly Place<Item>[];
  readonly moved: readonly Item[];
  readonly moreWidth: number;
};

const sum = (widths: readonly number[]) => widths.reduce((total, width) => total + width, 0);

export function arrangeTabs<Item extends Named>(
  daily: readonly Item[],
  firstToLeave: readonly string[],
  { width, labelWidth, moreWidth }: Space,
): Arrangement<Item> {
  const choices = Array.from({ length: firstToLeave.length + 1 }, (_, count) =>
    daily.filter(({ name }) => !firstToLeave.slice(0, count).includes(name)),
  );
  const needed = (items: readonly Item[]) => [
    ...items.map(({ name }) => Math.max(touchTarget, labelWidth(name))),
    Math.max(touchTarget, moreWidth),
  ];
  const shown = choices.find((items) => sum(needed(items)) <= width) ?? choices.at(-1) ?? daily;
  const widths = needed(shown);
  const spare = (width - sum(widths)) / widths.length;
  const placeWidth = (index: number) =>
    Math.floor(Math.max(touchTarget, Math.min(widestPlace, (widths[index] ?? 0) + spare)));
  return {
    places: shown.map((item, index) => ({ item, width: placeWidth(index) })),
    moved: daily.filter((item) => !shown.includes(item)),
    moreWidth: placeWidth(shown.length),
  };
}
