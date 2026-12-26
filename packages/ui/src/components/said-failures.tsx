import { createContext, use, useEffect, useId, type ReactNode } from 'react';

type Hear = (id: string) => () => void;

const Hearing = createContext<Hear | undefined>(undefined);

type HearsFailuresProps = { readonly onSaid: Hear | undefined; readonly children: ReactNode };

export function HearsFailures({ onSaid, children }: HearsFailuresProps) {
  return <Hearing value={onSaid}>{children}</Hearing>;
}

export function useSaidFailure(): void {
  const onSaid = use(Hearing);
  const id = useId();
  useEffect(() => onSaid?.(id), [onSaid, id]);
}
