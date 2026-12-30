import type { UseQueryResult } from '@tanstack/react-query';
import { useState } from 'react';

type Loading = { readonly data: unknown; readonly error: Error | null };

export function useLastingError({ data, error }: Loading): Error | null {
  const [last, setLast] = useState(error);
  const lasting = error ?? (data === undefined ? last : null);
  if (lasting !== last) setLast(lasting);
  return lasting;
}

type Asked = Loading &
  Partial<Pick<UseQueryResult, 'errorUpdateCount'>> & { readonly refetch: () => Promise<unknown> };

export function useErrorUntilAskedAgain({ data, error, errorUpdateCount = 0, refetch }: Asked) {
  const lasting = useLastingError({ data, error });
  const [isAskedAgain, setAskedAgain] = useState(false);
  const askAgain = () => {
    setAskedAgain(true);
    void refetch().finally(() => setAskedAgain(false));
  };
  const hasFailedBefore = errorUpdateCount > 0 && !isAskedAgain;
  return { error: hasFailedBefore ? lasting : error, askAgain };
}
