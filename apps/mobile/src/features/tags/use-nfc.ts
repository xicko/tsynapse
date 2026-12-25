import { useQuery } from '@tanstack/react-query';
import { tsynapseNative } from 'tsynapse-native';

import { tagKeys } from './keys';

export const canUseTags = () => (tsynapseNative.tags?.readState() ?? 'missing') !== 'missing';

export function useNfcIsOff(): boolean {
  const { data } = useQuery({
    queryKey: tagKeys.nfc,
    queryFn: () => tsynapseNative.tags?.readState() ?? 'missing',
    networkMode: 'always',
    staleTime: 0,
    refetchInterval: 3_000,
    refetchOnWindowFocus: 'always',
  });
  return data === 'off';
}
