import { useEffect, useId } from 'react';

const covers = new Set<string>();

export const coversPage = (): boolean => covers.size > 0;

export function useCoversPage(): void {
  const id = useId();
  useEffect(() => {
    covers.add(id);
    return () => {
      covers.delete(id);
    };
  }, [id]);
}
