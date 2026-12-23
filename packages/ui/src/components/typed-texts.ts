import { useEffect, useId, useState } from 'react';

const typed = new Set<string>();

export function holdsTypedText(): boolean {
  return typed.size > 0;
}

export function useTypedText(text: string | undefined): void {
  const id = useId();
  const [first] = useState(text);
  const isTyped = text !== undefined && text.trim() !== '' && text !== first;
  useEffect(() => {
    if (!isTyped) return undefined;
    typed.add(id);
    return () => {
      typed.delete(id);
    };
  }, [id, isTyped]);
}
