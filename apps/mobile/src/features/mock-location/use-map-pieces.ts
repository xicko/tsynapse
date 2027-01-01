import { t } from '@lingui/core/macro';
import { Platform } from 'react-native';

import { encodeBase64 } from '@/features/terminals/connection/bytes';
import { hubFetch } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';

import type { MapPiece } from './map/map-types';

export function useMapPieces(): (address: string) => Promise<MapPiece> {
  const { route } = useHub();
  return async (address) => {
    const answer = await hubFetch(new Request(`${route.address()}/api/v1/map/tiles/${address}`));
    if (!answer.ok) throw new Error(t`The hub did not send it.`);
    const bytes = await answer.arrayBuffer();
    return Platform.OS === 'web' ? bytes : encodeBase64(new Uint8Array(bytes));
  };
}
