import { createContext, use, useCallback, useEffect, useId, useMemo, useState } from 'react';

type Count = () => () => void;

type Inside = { readonly note: Count; readonly hold: Count; readonly isHeld: boolean };

const typed = new Set<string>();
const free: { readonly readOnly?: true } = {};
const held: typeof free = { readOnly: true };

export const TypedInside = createContext<Inside | undefined>(undefined);

export function holdsTypedText(): boolean {
  return typed.size > 0;
}

export function useTypedText(text: string | undefined): typeof free {
  const id = useId();
  const { note, isHeld } = use(TypedInside) ?? {};
  const [first] = useState(text);
  const isTyped = text !== undefined && text.trim() !== '' && text !== first;
  useEffect(() => {
    if (!isTyped) return undefined;
    typed.add(id);
    const forget = note?.();
    return () => {
      typed.delete(id);
      forget?.();
    };
  }, [id, isTyped, note]);
  return isHeld ? held : free;
}

export function useHeldTyping(isOn: boolean): void {
  const hold = use(TypedInside)?.hold;
  useEffect(() => (isOn ? hold?.() : undefined), [isOn, hold]);
}

function useCount() {
  const [count, setCount] = useState(0);
  const add = useCallback(() => {
    setCount((before) => before + 1);
    return () => setCount((before) => before - 1);
  }, []);
  return [count > 0, add] as const;
}

export function useTypedInside() {
  const [holdsTyped, note] = useCount();
  const [isHeld, hold] = useCount();
  const inside = useMemo<Inside>(() => ({ note, hold, isHeld }), [note, hold, isHeld]);
  return { holdsTyped, inside };
}
