import { useEffect, useEffectEvent, useRef } from 'react';

import { useHub } from '@/hub/hub-session';

const betweenLooks = 10_000;

type Looks = {
  readonly look: () => void;
  readonly cameAt: number;
  readonly own: string | null | undefined;
};

export function useLooks({ look, cameAt, own }: Looks): void {
  const { listen } = useHub();
  const lookedAt = useRef(0);
  const next = useRef<ReturnType<typeof setTimeout>>(undefined);

  const lookNow = useEffectEvent(() => {
    next.current = undefined;
    lookedAt.current = Date.now();
    look();
  });
  const lookSoon = useEffectEvent(() => {
    if (next.current !== undefined) return;
    const since = Date.now() - lookedAt.current;
    if (since >= betweenLooks || since < 0) lookNow();
    else next.current = setTimeout(() => lookNow(), betweenLooks - since);
  });

  useEffect(() => lookSoon(), [cameAt]);
  useEffect(
    () =>
      listen({
        onEvent: () => undefined,
        onReady: ({ release }) => {
          if (release && release !== own) lookSoon();
        },
      }),
    [listen, own],
  );
  useEffect(
    () => () => {
      clearTimeout(next.current);
      next.current = undefined;
    },
    [],
  );
}
