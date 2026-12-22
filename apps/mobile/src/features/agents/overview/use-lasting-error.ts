import { useState } from 'react';

type Loading = { readonly data: unknown; readonly error: Error | null };

export function useLastingError({ data, error }: Loading): Error | null {
  const [last, setLast] = useState(error);
  const lasting = error ?? (data === undefined ? last : null);
  if (lasting !== last) setLast(lasting);
  return lasting;
}
