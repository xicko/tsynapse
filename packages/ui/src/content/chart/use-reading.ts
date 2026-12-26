import { useCallback, useState } from 'react';

import type { Plan } from './plan';

export function useReading({ moments }: Plan) {
  const [at, setAt] = useState<number>();
  const found = at === undefined ? -1 : moments.findIndex((moment) => moment.at === at);
  const isRead = found >= 0;
  const index = isRead ? found : moments.length - 1;
  const read = useCallback(
    (wanted: number | undefined) => setAt(wanted === undefined ? undefined : moments[wanted]?.at),
    [moments],
  );
  return { index, isRead, read, moment: moments[index] };
}
