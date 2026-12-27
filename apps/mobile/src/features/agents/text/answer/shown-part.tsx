import { Button } from '@tsynapse/ui';
import { useId, useMemo } from 'react';

import type { Block } from '../markdown/blocks';
import { limited } from '../markdown/limited';
import { useShare } from '../use-share';

export function useShownPart(blocks: readonly Block[], partsAtOnce: number, what = 'the answer') {
  const { shares, takeMore } = useShare(useId());
  const { blocks: shown, isWhole } = useMemo(
    () => limited(blocks, partsAtOnce * shares),
    [blocks, partsAtOnce, shares],
  );
  const more = isWhole ? null : (
    <Button look="outline" self="flex-start" onPress={takeMore}>
      {`Show more of ${what}`}
    </Button>
  );
  return { shown, more };
}
