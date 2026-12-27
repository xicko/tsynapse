import type { MenuItem } from './open-menu';

type MenuPart = { readonly name: string | undefined; readonly items: MenuItem[] };

const belongTogether = (one: MenuItem | undefined, other: MenuItem) =>
  one?.part === other.part && Boolean(one?.danger) === Boolean(other.danger);

export function partsOf(items: readonly MenuItem[]): readonly MenuPart[] {
  const parts: MenuPart[] = [];
  for (const item of items) {
    const last = parts.at(-1);
    if (last && belongTogether(last.items.at(-1), item)) last.items.push(item);
    else parts.push({ name: item.part, items: [item] });
  }
  return parts;
}
