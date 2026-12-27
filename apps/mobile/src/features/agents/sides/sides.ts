import { textIn, type ShownAddress } from '@/components/keep-in-address';

const parts = [
  'show',
  'request',
  'changes',
  'helper',
  'page',
  'project',
  'pull',
  'pulls',
  'terminal',
  'conversation',
  'at',
  'view',
] as const;
const places = ['left', 'right'] as const;
export const sideMark = 'data-side';

type Part = (typeof parts)[number];
export type SidePlace = (typeof places)[number];
export type SideAddress = Readonly<Partial<Record<Part, string>>>;

export type Sides = {
  readonly active: SideAddress;
  readonly other?: { readonly place: SidePlace; readonly address: SideAddress };
};

type Address = Readonly<Record<string, string>>;

const emptyAddress = Object.fromEntries([...parts, ...places].map((name) => [name, undefined]));

const besideChat = { changes: undefined, page: undefined, terminal: undefined };

const facing = (place: SidePlace): SidePlace => (place === 'left' ? 'right' : 'left');

function sideFrom(read: (part: Part) => string | null | undefined): SideAddress {
  return Object.fromEntries(
    parts.flatMap((part) => {
      const value = read(part);
      return value ? [[part, value]] : [];
    }),
  );
}

const isEmpty = (side: SideAddress) => Object.keys(side).length === 0;

const showsSession = ({ show }: SideAddress, sessionId: string | undefined) =>
  show !== undefined && show === sessionId;

export function sidesIn(address: ShownAddress): Sides {
  const written = sideFrom((part) => textIn(address, part));
  const active = written.changes ? { show: written.changes, ...written } : written;
  const place = places.find((name) => textIn(address, name));
  if (!place || isEmpty(active)) return { active };
  const beside = new URLSearchParams(textIn(address, place));
  const other = sideFrom((part) => beside.get(part));
  if (isEmpty(other) || showsSession(other, active.show)) return { active };
  return { active, other: { place, address: other } };
}

export function addressOf({ active, other }: Sides): Address {
  return {
    ...active,
    ...(other ? { [other.place]: new URLSearchParams(other.address).toString() } : {}),
  };
}

export const changesTo = (sides: Sides): Readonly<Record<string, string | undefined>> => ({
  ...emptyAddress,
  ...addressOf(sides),
});

export function placeOf({ active, other }: Sides, sessionId: string): SidePlace | undefined {
  if (other && showsSession(other.address, sessionId)) return other.place;
  if (!showsSession(active, sessionId)) return undefined;
  return other ? facing(other.place) : 'left';
}

export function chosen(sides: Sides, place: SidePlace): Sides {
  const { active, other } = sides;
  if (other?.place !== place) return sides;
  return { active: other.address, other: { place: facing(place), address: active } };
}

export function opened(sides: Sides, next: SideAddress): Sides {
  const { active, other } = sides;
  if (!other || !next.show || showsSession(active, next.show)) return { ...sides, active: next };
  if (!showsSession(other.address, next.show)) return { ...sides, active: next };
  const reached = chosen(sides, other.place);
  return Object.keys(next).length > 1 ? { ...reached, active: next } : reached;
}

export function put(sides: Sides, sessionId: string, place: SidePlace): Sides {
  const { active, other } = sides;
  const next = { show: sessionId };
  if (isEmpty(active)) return { active: next };
  if (placeOf(sides, sessionId) === undefined) {
    const stays = other?.place === facing(place) ? other.address : active;
    return { active: next, other: { place: facing(place), address: stays } };
  }
  const found = placeOf(sides, sessionId) ?? place;
  if (!other || found === place) return chosen(sides, found);
  const moved = chosen(sides, found);
  return moved.other ? { ...moved, other: { ...moved.other, place: facing(place) } } : moved;
}

export function without(sides: Sides, place: SidePlace): Sides {
  const { active, other } = sides;
  if (!other) return { active: {} };
  return { active: other.place === place ? active : other.address };
}

export function besideSession(sides: Sides, sessionId: string, panel: SideAddress): Sides {
  const { active, other } = sides;
  const changed = (side: SideAddress) =>
    sideFrom((part) => ({ ...side, ...besideChat, show: sessionId, ...panel })[part]);
  if (other && !showsSession(active, sessionId) && showsSession(other.address, sessionId)) {
    return { active, other: { ...other, address: changed(other.address) } };
  }
  return { ...sides, active: changed(active) };
}

export function rewritten(sides: Sides, shown: SideAddress, wanted: SideAddress): Sides {
  const written = (side: SideAddress) =>
    keyOf(side) === keyOf(shown) ? sideFrom((part) => ({ ...side, ...wanted })[part]) : side;
  const { active, other } = sides;
  return {
    active: written(active),
    ...(other ? { other: { ...other, address: written(other.address) } } : {}),
  };
}

export type PlacedSide = {
  readonly place: SidePlace;
  readonly address: SideAddress;
  readonly isActive: boolean;
};

export function inOrder({ active, other }: Sides): readonly PlacedSide[] {
  if (!other) return [{ place: 'left', address: active, isActive: true }];
  const here = { place: facing(other.place), address: active, isActive: true };
  const there = { ...other, isActive: false };
  return other.place === 'left' ? [there, here] : [here, there];
}

export function keyOf(side: SideAddress): string {
  const { changes: _0, page: _1, terminal: _2, at: _3, view: _4, ...shown } = side;
  return new URLSearchParams(shown).toString();
}
