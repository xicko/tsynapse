import type { AddProtocolAction } from 'maplibre-gl';

import { decodeBase64 } from '@/features/terminals/connection/bytes';

import type { MapPiece } from './map-types';

export const scheme = 'hub';
export const styleAddress = `${scheme}://map/styles/positron`;

const begin = `${scheme}://map/`;
const ownAddresses = /"(?:https?:\/\/[^/"]+)?\/api\/v1\/map\/tiles\//g;

const bytesOf = (piece: MapPiece): ArrayBuffer =>
  typeof piece === 'string' ? decodeBase64(piece).buffer : piece;

export function pieceReader(read: (address: string) => Promise<MapPiece>): AddProtocolAction {
  return async ({ url, type }) => {
    const bytes = bytesOf(await read(url.slice(begin.length)));
    if (type !== 'json') return { data: bytes };
    const text = new TextDecoder().decode(bytes).replace(ownAddresses, `"${begin}`);
    return { data: JSON.parse(text) };
  };
}
