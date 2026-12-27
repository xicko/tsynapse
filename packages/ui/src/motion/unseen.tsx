import { createContext, use, type ReactNode } from 'react';

const Unseen = createContext(false);

type UnseenWhileProps = { readonly unseen: boolean; readonly children: ReactNode };

export function UnseenWhile({ unseen, children }: UnseenWhileProps) {
  const isInside = use(Unseen);
  return <Unseen value={isInside || unseen}>{children}</Unseen>;
}

export function useUnseen(): boolean {
  return use(Unseen);
}
