import { addProtocol, removeProtocol, type AddProtocolAction } from 'maplibre-gl';

import { decodeBase64 } from '@/features/terminals/connection/bytes';

import type { MapPiece } from './map-types';

let opened = 0;

export type Pieces = { readonly style: string; readonly close: () => void };

const ownAddresses = /"(?:https?:\/\/[^/"]+)?\/api\/v1\/map\/tiles\//g;

const bytesOf = (piece: MapPiece): ArrayBuffer =>
  typeof piece === 'string' ? decodeBase64(piece).buffer : piece;

type Read = (address: string) => Promise<MapPiece>;

function reader(begin: string, read: Read): AddProtocolAction {
  return async ({ url, type }) => {
    const bytes = bytesOf(await read(url.slice(begin.length)));
    if (type !== 'json') return { data: bytes };
    const text = new TextDecoder().decode(bytes).replace(ownAddresses, `"${begin}`);
    return { data: JSON.parse(text) };
  };
}

export function openPieces(read: Read): Pieces {
  opened += 1;
  const scheme = `hub${opened}`;
  const begin = `${scheme}://map/`;
  addProtocol(scheme, reader(begin, read));
  return { style: `${begin}styles/positron`, close: () => removeProtocol(scheme) };
}
