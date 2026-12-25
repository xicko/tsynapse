import { createContext, use, type ReactNode } from 'react';

const Awake = createContext(true);

type RestsWhenProps = { readonly resting: boolean; readonly children: ReactNode };

export function RestsWhen({ resting, children }: RestsWhenProps) {
  const isAwake = use(Awake);
  return <Awake value={isAwake && !resting}>{children}</Awake>;
}

export function useAwake(): boolean {
  return use(Awake);
}
