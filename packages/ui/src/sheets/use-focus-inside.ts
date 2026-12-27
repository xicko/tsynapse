import { useCallback, useEffect, useRef, useState } from 'react';
import type { TamaguiElement } from 'tamagui';

const field = 'input, textarea';
const pressable = 'button, [tabindex="0"]';

export const focusable = `${field}, ${pressable}`;
export const opensAKeyboard = () => window.matchMedia('(pointer: coarse)').matches;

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
  const { element: card, place: placeCard } = usePart();
  const { element: body, place: placeBody } = usePart();
  const { element: buttons, place: placeButtons } = usePart();
  useFocusBack();
  useEffect(() => {
    if (!isOnTop || card.current?.contains(document.activeElement)) return;
    const first =
      (opensAKeyboard() ? null : body.current?.querySelector<HTMLElement>(field)) ??
      body.current?.querySelector<HTMLElement>(pressable) ??
      buttons.current?.querySelector<HTMLElement>(pressable) ??
      card.current?.querySelector<HTMLElement>(pressable);
    first?.focus({ preventScroll: true });
  }, [isOnTop, card, body, buttons]);
  return { body, placeCard, placeBody, placeButtons };
}
