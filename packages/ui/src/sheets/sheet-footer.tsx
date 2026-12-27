import {
  createContext,
  Fragment,
  use,
  useId,
  useLayoutEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';

type Place = {
  readonly put: (id: string, row: ReactNode) => void;
  readonly take: (id: string) => void;
};

export const FooterPlace = createContext<Place | undefined>(undefined);

export function SheetFooter({ children }: { readonly children: ReactNode }) {
  const place = use(FooterPlace);
  const id = useId();
  useLayoutEffect(() => place?.put(id, children), [place, id, children]);
  useLayoutEffect(() => () => place?.take(id), [place, id]);
  return place ? null : children;
}

export function useFooter() {
  const [rows, setRows] = useState<ReadonlyMap<string, ReactNode>>(new Map());
  const place = useMemo<Place>(
    () => ({
      put: (id, row) => setRows((before) => new Map(before).set(id, row)),
      take: (id) => setRows((before) => new Map([...before].filter(([one]) => one !== id))),
    }),
    [],
  );
  const footer = [...rows].map(([id, row]) => <Fragment key={id}>{row}</Fragment>);
  return { place, footer };
}
