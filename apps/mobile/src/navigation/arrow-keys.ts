import type { KeyboardEvent } from 'react';
import { Platform, type KeyDownEvent } from 'react-native';

function placeAfterKey(key: string, place: number, count: number): number | undefined {
  switch (key) {
    case 'ArrowRight':
      return (place + 1) % count;
    case 'ArrowLeft':
      return (place - 1 + count) % count;
    case 'Home':
      return 0;
    case 'End':
      return count - 1;
    default:
      return undefined;
  }
}

export function moveFocus(event: KeyboardEvent<HTMLElement>) {
  if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  const items = Array.from(event.currentTarget.querySelectorAll<HTMLElement>('[role="tab"]'));
  const place = items.findIndex((item) => item === event.target);
  if (place === -1) return;
  const next = placeAfterKey(event.key, place, items.length);
  if (next === undefined) return;
  event.preventDefault();
  items[next]?.focus();
}

const onKeyDown = moveFocus as unknown as (event: KeyDownEvent) => void;

export const arrowKeys = Platform.OS === 'web' ? { onKeyDown } : {};
