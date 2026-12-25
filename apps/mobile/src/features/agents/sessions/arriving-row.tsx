import { Reveal, useAwake } from '@tsynapse/ui';
import { useEffect, useState, type ReactNode } from 'react';

import type { Arrivals } from './arrivals';

type ArrivingRowProps = {
  readonly id: string;
  readonly arrivals: Arrivals;
  readonly isNew: boolean;
  readonly children: ReactNode;
};

export function ArrivingRow({ id, arrivals, isNew, children }: ArrivingRowProps) {
  const isAwake = useAwake();
  const [arrives] = useState(() => isAwake && (isNew || arrivals.isEntering(id)));
  useEffect(() => arrivals.entered(id), [arrivals, id]);
  if (!arrives) return children;
  return (
    <Reveal open appears follows>
      {children}
    </Reveal>
  );
}
