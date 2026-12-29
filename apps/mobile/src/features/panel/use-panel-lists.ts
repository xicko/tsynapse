import { t } from '@lingui/core/macro';
import { useEffect, useMemo } from 'react';

import { useClips } from '@/features/clipboard/clip-queries';
import { usePins } from '@/features/clipboard/pin-queries';
import { useDeviceName } from '@/features/clipboard/use-device-name';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { listsOf } from './panel-entries';

function useEveryClip(withPictures: boolean) {
  const { data, error, isPending, refetch, ...pages } = useClips('', withPictures);
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = pages;
  useEffect(() => {
    if (hasNextPage && !isFetchingNextPage) void fetchNextPage();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);
  const misses = useTellMissing({ data, error, refetch, isLoading: false }, t`copied texts`);
  return { clips: data, isPending, misses, refetch };
}

export function usePanelLists(typed: string, withPictures: boolean) {
  const { clips, isPending, misses, refetch } = useEveryClip(withPictures);
  const { data: pins, error, isOffered, isLoading, refetch: refetchPins } = usePins();
  useTellMissing(
    { data: pins, error, refetch: refetchPins, isLoading, holdsPage: false },
    t`pinned texts`,
  );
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
    misses,
    canPin: isOffered,
    refresh: () => void Promise.all([refetch(), refetchPins()]),
  };
}
