import { createContext, use, useCallback, useEffect, useId, useState } from 'react';

const typed = new Set<string>();

export const TypedInside = createContext<(() => () => void) | undefined>(undefined);

export function holdsTypedText(): boolean {
  return typed.size > 0;
}

export function useTypedText(text: string | undefined): void {
  const id = useId();
  const note = use(TypedInside);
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
}

export function useTypedInside() {
  const [count, setCount] = useState(0);
  const note = useCallback(() => {
    setCount((before) => before + 1);
    return () => setCount((before) => before - 1);
  }, []);
  return { holdsTyped: count > 0, note };
}
