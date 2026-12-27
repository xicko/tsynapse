import { oneOff } from '@tsynapse/ui';

export type Direction = 'right' | 'down';

type Halves = {
  readonly direction: Direction;
  readonly share: number;
  readonly first: Layout;
  readonly second: Layout;
};
export type Layout = string | Halves;

export type Size = { readonly width: number; readonly height: number };
export type Area = Size & { readonly left: number; readonly top: number };
export type Line = {
  readonly path: string;
  readonly direction: Direction;
  readonly share: number;
  readonly area: Area;
  readonly first: Layout;
  readonly second: Layout;
};
export type Arrow = 'left' | 'right' | 'up' | 'down';

export const mostShown = 4;
export const titleHeight = oneOff(36, 'a lower head leaves more lines to a terminal');
const half = 50;
const whole: Area = { left: 0, top: 0, width: 100, height: 100 };
const letters = { right: 'r', down: 'd' } as const;

export function idsIn(layout: Layout): readonly string[] {
  if (typeof layout === 'string') return [layout];
  return [...idsIn(layout.first), ...idsIn(layout.second)];
}

function mapped(layout: Layout, change: (id: string) => Layout): Layout {
  if (typeof layout === 'string') return change(layout);
  return {
    ...layout,
    first: mapped(layout.first, change),
    second: mapped(layout.second, change),
  };
}

export function replaced(layout: Layout, terminalId: string, by: string): Layout {
  return mapped(layout, (id) => (id === terminalId ? by : id));
}

export function divided(
  layout: Layout,
  terminalId: string,
  { direction, added }: { readonly direction: Direction; readonly added: string },
): Layout {
  return mapped(layout, (id) =>
    id === terminalId ? { direction, share: half, first: id, second: added } : id,
  );
}

export function without(layout: Layout, gone: (id: string) => boolean): Layout | undefined {
  if (typeof layout === 'string') return gone(layout) ? undefined : layout;
  const first = without(layout.first, gone);
  const second = without(layout.second, gone);
  return first && second ? { ...layout, first, second } : (first ?? second);
}

export function moved(layout: Layout, path: string, share: number): Layout {
  if (typeof layout === 'string') return layout;
  const [turn, ...rest] = path;
  if (turn === undefined) return { ...layout, share };
  const part = turn === '0' ? 'first' : 'second';
  return { ...layout, [part]: moved(layout[part], rest.join(''), share) };
}

function parts({ direction, share }: Halves, area: Area): readonly [Area, Area] {
  const { left, top, width, height } = area;
  if (direction === 'right') {
    const taken = (width * share) / 100;
    return [
      { ...area, width: taken },
      { ...area, left: left + taken, width: width - taken },
    ];
  }
  const taken = (height * share) / 100;
  return [
    { ...area, height: taken },
    { ...area, top: top + taken, height: height - taken },
  ];
}

type Drawn = { readonly areas: ReadonlyMap<string, Area>; readonly lines: readonly Line[] };

export function drawn(layout: Layout, area: Area = whole, path = ''): Drawn {
  if (typeof layout === 'string') return { areas: new Map([[layout, area]]), lines: [] };
  const [firstArea, secondArea] = parts(layout, area);
  const first = drawn(layout.first, firstArea, `${path}0`);
  const second = drawn(layout.second, secondArea, `${path}1`);
  return {
    areas: new Map([...first.areas, ...second.areas]),
    lines: [{ ...layout, path, area }, ...first.lines, ...second.lines],
  };
}

const needsAcross = { right: 'width', down: 'height' } as const;

function leastOf(layout: Layout, side: keyof Size, least: Size): number {
  if (typeof layout === 'string') return least[side];
  const first = leastOf(layout.first, side, least);
  const second = leastOf(layout.second, side, least);
  if (needsAcross[layout.direction] !== side) return Math.max(first, second);
  return Math.max((first * 100) / layout.share, (second * 100) / (100 - layout.share));
}

export function fits(layout: Layout, room: Size, least: Size): boolean {
  return (
    leastOf(layout, 'width', least) <= room.width && leastOf(layout, 'height', least) <= room.height
  );
}

export function limitsOf(line: Line, room: Size, least: Size) {
  const side = needsAcross[line.direction];
  const length = (line.area[side] * room[side]) / 100;
  return {
    length,
    least: leastOf(line.first, side, least),
    most: length - leastOf(line.second, side, least),
  };
}

const overlap = (from: number, long: number, otherFrom: number, otherLong: number) =>
  Math.min(from + long, otherFrom + otherLong) - Math.max(from, otherFrom);

export function neighbourOf(layout: Layout, terminalId: string, arrow: Arrow): string | undefined {
  const { areas } = drawn(layout);
  const own = areas.get(terminalId);
  if (!own) return undefined;
  const across = arrow === 'left' || arrow === 'right';
  const [start, length, side, wide] = across
    ? (['left', 'width', 'top', 'height'] as const)
    : (['top', 'height', 'left', 'width'] as const);
  const ahead = arrow === 'right' || arrow === 'down';
  const found = [...areas].flatMap(([id, area]) => {
    const distance = ahead
      ? area[start] - own[start] - own[length]
      : own[start] - area[start] - area[length];
    const shared = overlap(own[side], own[wide], area[side], area[wide]);
    return id !== terminalId && distance > -1 && shared > 1 ? [{ id, distance, shared }] : [];
  });
  found.sort((one, other) => one.distance - other.distance || other.shared - one.shared);
  return found[0]?.id;
}

export function addressOf(layout: Layout): string {
  if (typeof layout === 'string') return layout;
  const { direction, share, first, second } = layout;
  return `${letters[direction]}${share}(${addressOf(first)},${addressOf(second)})`;
}

type Read = { readonly layout: Layout; readonly rest: string };

function read(text: string): Read | undefined {
  const opening = /^([rd])(\d{1,2})\(/.exec(text);
  if (!opening) {
    const id = /^[\w-]+/.exec(text)?.[0];
    return id === undefined ? undefined : { layout: id, rest: text.slice(id.length) };
  }
  const [start, letter, share] = opening;
  const first = read(text.slice(start.length));
  const second = first?.rest.startsWith(',') ? read(first.rest.slice(1)) : undefined;
  if (!first || !second?.rest.startsWith(')') || Number(share) === 0) return undefined;
  const direction = letter === letters.right ? 'right' : 'down';
  return {
    layout: { direction, share: Number(share), first: first.layout, second: second.layout },
    rest: second.rest.slice(1),
  };
}

export function layoutFrom(address: string | undefined): Layout | undefined {
  const found = address === undefined ? undefined : read(address);
  if (!found || found.rest !== '') return undefined;
  const ids = idsIn(found.layout);
  return ids.length <= mostShown && new Set(ids).size === ids.length ? found.layout : undefined;
}
