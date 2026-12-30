import { openMenu, type MenuItem, type MenuPlace } from './open-menu';

const distance = 4;

export function showMenu(
  title: string,
  items: readonly MenuItem[],
  pressed: object,
  { atEnd = false }: MenuPlace = {},
): void {
  const button = (pressed as { readonly currentTarget: HTMLElement }).currentTarget;
  const { left, right, top, bottom } = button.getBoundingClientRect();
  const endsAt = atEnd && getComputedStyle(button).direction !== 'rtl';
  const above = top > window.innerHeight / 2;
  openMenu({
    title,
    items,
    x: endsAt ? right : left,
    endsAt,
    y: above ? top - distance : bottom + distance,
    above,
    leave: () => button.focus({ preventScroll: true }),
  });
}
