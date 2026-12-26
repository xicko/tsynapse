import { useEffect, useMemo } from 'react';

import { useClips } from '@/features/clipboard/clip-queries';
import { usePins } from '@/features/clipboard/pin-queries';
import { useDeviceName } from '@/features/clipboard/use-device-name';
import { useNow } from '@/time/use-now';

import { listsOf } from './panel-entries';

function useEveryClip() {
  const { data, isPending, refetch, hasNextPage, isFetchingNextPage, fetchNextPage } = useClips('');
  useEffect(() => {
    if (hasNextPage && !isFetchingNextPage) void fetchNextPage();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);
  return { clips: data, isPending, refetch };
}

export function usePanelLists(typed: string) {
  const { clips, isPending, refetch } = useEveryClip();
  const { data: pins, isOffered, refetch: refetchPins } = usePins();
  const nameOf = useDeviceName();
  const now = useNow();
  const lists = useMemo(
    () =>
      listsOf({
        pins: pins ?? [],
        clips: clips ?? [],
        typed,
        now,
        nameOf,
      }),
    [pins, clips, typed, now, nameOf],
  );
  return {
    ...lists,
    isPending,
    canPin: isOffered,
    refresh: () => void Promise.all([refetch(), refetchPins()]),
  };
}
