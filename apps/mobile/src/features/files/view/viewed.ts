import type { File as HubFile } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';
import { useHubAddress } from '@/hub/use-hub-address';

import { thumbnailAddress, viewAddress } from './addresses';
import { viewKindOf, type ViewKind } from './view-kind';

export type ReadPart = (
  begin: number,
  end: number,
  signal: AbortSignal,
) => Promise<ArrayBuffer | undefined>;

export type Viewed = {
  readonly id: string;
  readonly name: string;
  readonly kind: ViewKind | undefined;
  readonly viewType: string | undefined;
  readonly sizeBytes: number;
  readonly address: string;
  readonly thumbnail: string | undefined;
  readonly readPart: ReadPart;
};

export function useViewOfFile(file: HubFile): Viewed {
  const { api } = useHub();
  const hubAddress = useHubAddress();
  const { id, name, viewType, sizeBytes, hasThumbnail } = file;
  return {
    id,
    name,
    kind: viewKindOf(file),
    viewType,
    sizeBytes,
    address: viewAddress(hubAddress, id),
    thumbnail: hasThumbnail ? thumbnailAddress(hubAddress, id) : undefined,
    readPart: async (begin, end, signal) => {
      const { data } = await api.GET('/files/{fileId}/view', {
        params: { path: { fileId: id }, header: { Range: `bytes=${begin}-${end - 1}` } },
        parseAs: 'arrayBuffer',
        signal,
      });
      return data;
    },
  };
}
