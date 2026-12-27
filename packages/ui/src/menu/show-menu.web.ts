import { openMenu, type MenuItem } from './open-menu';

const distance = 4;

export function showMenu(title: string, items: readonly MenuItem[], pressed: object): void {
  const button = (pressed as { readonly currentTarget: HTMLElement }).currentTarget;
  const { left, top, bottom } = button.getBoundingClientRect();
  const above = top > window.innerHeight / 2;
  openMenu({
    title,
    items,
    x: left,
    y: above ? top - distance : bottom + distance,
    above,
    leave: () => button.focus({ preventScroll: true }),
  });
}
