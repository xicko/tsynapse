import { useEffect, useEffectEvent } from 'react';

type Query = { readonly isError: boolean; readonly refetch: () => Promise<unknown> };

export function useLookAgainWhenBack(away: boolean, query: Query): void {
  const lookAgain = useEffectEvent(() => {
    if (query.isError) void query.refetch();
  });
  useEffect(() => {
    if (!away) lookAgain();
  }, [away]);
}
