import { useEffect, useRef } from 'react';

const field = 'input, textarea';
const pressable = 'button, [tabindex="0"]';

export function useFocusInside(isOnTop: boolean) {
  const card = useRef<HTMLElement>(null);
  const body = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!isOnTop) return;
    const opensAKeyboard = window.matchMedia('(pointer: coarse)').matches;
    const first =
      (opensAKeyboard ? null : body.current?.querySelector<HTMLElement>(field)) ??
      body.current?.querySelector<HTMLElement>(pressable) ??
      card.current?.querySelector<HTMLElement>(pressable);
    first?.focus({ preventScroll: true });
  }, [isOnTop]);
  return { card, body };
}
