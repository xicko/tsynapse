import { createContext, use, useLayoutEffect } from 'react';

type Tell = (isEmpty: boolean) => void;

export const TellEmpty = createContext<Tell | undefined>(undefined);

export function useTellEmpty(isEmpty: boolean): void {
  const tell = use(TellEmpty);
  useLayoutEffect(() => {
    tell?.(isEmpty);
    return () => tell?.(false);
  }, [tell, isEmpty]);
}
