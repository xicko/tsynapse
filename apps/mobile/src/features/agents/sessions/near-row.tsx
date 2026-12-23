import { useEffect, useRef, useState, type ReactNode } from 'react';
import { View, type HostInstance } from 'react-native';

const margin = 1_500;

type Listener = (entry: IntersectionObserverEntry) => void;
type Box = { readonly width: number; readonly height: number };

export type NearRows = {
  readonly scrollIn: (scroller: Element) => void;
  readonly watch: (row: Element, listener: Listener) => () => void;
};

export function createNearRows(): NearRows {
  const listeners = new WeakMap<Element, Listener>();
  let observer: IntersectionObserver | undefined;

  return {
    scrollIn: (scroller) => {
      observer = new IntersectionObserver(
        (entries) => {
          for (const entry of entries) listeners.get(entry.target)?.(entry);
        },
        { root: scroller, rootMargin: `${margin}px 0px` },
      );
    },
    watch: (row, listener) => {
      listeners.set(row, listener);
      observer?.observe(row);
      return () => observer?.unobserve(row);
    },
  };
}

type NearRowProps = {
  readonly rows: NearRows;
  readonly width: number;
  readonly children: ReactNode;
};

export function NearRow({ rows, width, children }: NearRowProps) {
  const element = useRef<HostInstance>(null);
  const [far, setFar] = useState<Box>();
  const height = far?.width === width ? far.height : undefined;

  useEffect(() => {
    const row = element.current as unknown as Element | null;
    if (!row) return;
    return rows.watch(row, ({ isIntersecting, boundingClientRect }) =>
      setFar(isIntersecting ? undefined : { width, height: boundingClientRect.height }),
    );
  }, [rows, width]);

  return (
    <View ref={element} style={height === undefined ? undefined : { height }}>
      {height === undefined ? children : null}
    </View>
  );
}
