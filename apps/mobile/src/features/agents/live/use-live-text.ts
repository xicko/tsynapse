import { useSyncExternalStore } from 'react';

import type { LiveBlocks } from './live-blocks';

export function useLiveText(live: LiveBlocks, id: string): string {
  const read = () => live.textOf(id);
  return useSyncExternalStore(live.subscribe, read, read);
}
