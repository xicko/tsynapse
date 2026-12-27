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

function isRemovalKey(event: KeyboardEvent): boolean {
  const { key, altKey, ctrlKey, metaKey, shiftKey, repeat, target, currentTarget } = event;
  if (altKey || ctrlKey || metaKey || shiftKey || repeat || target !== currentTarget) return false;
  return key === 'Delete' || key === 'Backspace';
}

export function menuTrigger(title: string, items: readonly MenuItem[]): object {
  if (items.length === 0) return {};
  const removal = items.find(({ danger, blocked }) => danger && blocked === undefined);
  return {
    onKeyDown: (event: KeyboardEvent) => {
      if (!removal || !isRemovalKey(event)) return;
      event.preventDefault();
      removal.run();
    },
    onContextMenu: (event: MouseEvent) => {
      const row = event.currentTarget as HTMLElement;
      if (keepsItsOwnMenu(event.target as Element)) return;
      event.preventDefault();
      const leave = () => row.focus({ preventScroll: true });
      openMenu({ title, items, ...placeOf(event, row), leave });
    },
  };
}
