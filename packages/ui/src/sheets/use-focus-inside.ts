import { useCallback, useEffect, useRef, useState } from 'react';
import type { TamaguiElement } from 'tamagui';

const field = 'input, textarea';
const pressable = 'button, [tabindex="0"]';

function usePart() {
  const element = useRef<HTMLElement>(null);
  const place = useCallback((given: TamaguiElement | null) => {
    element.current = given instanceof HTMLElement ? given : null;
  }, []);
  return { element, place };
}

function useFocusBack() {
  const [opener] = useState(() => document.activeElement);
  useEffect(
    () => () => {
      const isLost = document.activeElement === document.body;
      if (isLost && opener instanceof HTMLElement) opener.focus({ preventScroll: true });
    },
    [opener],
  );
}

export function useFocusInside(isOnTop: boolean) {
  const card = useRef<HTMLElement>(null);
  const body = useRef<HTMLElement>(null);
  const buttons = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!isOnTop || card.current?.contains(document.activeElement)) return;
    const opensAKeyboard = window.matchMedia('(pointer: coarse)').matches;
    const first =
      (opensAKeyboard ? null : body.current?.querySelector<HTMLElement>(field)) ??
      body.current?.querySelector<HTMLElement>(pressable) ??
      buttons.current?.querySelector<HTMLElement>(pressable) ??
      card.current?.querySelector<HTMLElement>(pressable);
    first?.focus({ preventScroll: true });
  }, [isOnTop]);
  return { card, body, buttons };
}
