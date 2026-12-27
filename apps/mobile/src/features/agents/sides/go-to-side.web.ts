import { isCovered } from '@/keyboard/free-keys';

import { changeSides } from './shown-sides';
import { chosen, sideMark, type SidePlace } from './sides';

export function goToSide(place: SidePlace): void {
  if (isCovered()) return;
  changeSides((sides) => chosen(sides, place));
  document.querySelector<HTMLElement>(`[${sideMark}=${place}] textarea`)?.focus();
}
