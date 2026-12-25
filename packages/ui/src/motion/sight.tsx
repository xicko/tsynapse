import { createContext, use, type ReactNode } from 'react';

type Edges = { readonly top: number; readonly bottom: number };

export type Seen = { readonly getBoundingClientRect?: () => Edges };

type FrameOf = () => Seen | null | undefined;

export type Sight = {
  readonly frame: FrameOf;
  readonly framedBy: (frame: FrameOf) => void;
  readonly watch: (look: () => void) => () => void;
  readonly moved: () => void;
};

const calmBetweenLooks = 100;
const SightOfList = createContext<Sight | undefined>(undefined);

export function createSight(): Sight {
  let frameOf: FrameOf = () => undefined;
  const looks = new Set<() => void>();
  let timer: ReturnType<typeof setTimeout> | undefined;
  const lookAll = () => {
    timer = undefined;
    for (const look of looks) look();
  };
  return {
    frame: () => frameOf(),
    framedBy: (frame) => {
      frameOf = frame;
    },
    watch: (look) => {
      looks.add(look);
      return () => void looks.delete(look);
    },
    moved: () => {
      if (looks.size > 0) timer ??= setTimeout(lookAll, calmBetweenLooks);
    },
  };
}

export function isWithin(part: Edges, frame: Edges): boolean {
  return part.bottom > frame.top && part.top < frame.bottom;
}

type InSightProps = { readonly of: Sight; readonly children: ReactNode };

export function InSight({ of: sight, children }: InSightProps) {
  return <SightOfList value={sight}>{children}</SightOfList>;
}

export function useSight(): Sight | undefined {
  return use(SightOfList);
}
