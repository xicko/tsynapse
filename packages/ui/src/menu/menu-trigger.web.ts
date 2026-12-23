import { openMenu, type MenuItem } from './open-menu';

const hasOwnMenu = 'a[href], input, textarea';

function keepsItsOwnMenu(target: Element): boolean {
  if (target.closest(hasOwnMenu)) return true;
  const selection = getSelection();
  if (selection === null || selection.isCollapsed) return false;
  return selection.getRangeAt(0).intersectsNode(target);
}

function placeOf(event: MouseEvent, row: Element) {
  if (event.clientX !== 0 || event.clientY !== 0) return { x: event.clientX, y: event.clientY };
  const { left, bottom } = row.getBoundingClientRect();
  return { x: left, y: bottom };
}

export function menuTrigger(_title: string, items: readonly MenuItem[]): object {
  if (items.length === 0) return {};
  return {
    onContextMenu: (event: MouseEvent) => {
      const row = event.currentTarget as HTMLElement;
      if (keepsItsOwnMenu(event.target as Element)) return;
      event.preventDefault();
      openMenu({ items, ...placeOf(event, row), leave: () => row.focus({ preventScroll: true }) });
    },
  };
}
