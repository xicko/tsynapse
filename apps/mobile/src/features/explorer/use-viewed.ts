import { useQuery } from '@tanstack/react-query';

import { useHubAddress } from '@/hub/use-hub-address';
import type { Viewed } from '@/features/files/view/viewed';

import { useExplorerOf, useThumbnail } from './explorer-queries';
import { explorerKeys } from './keys';
import { viewKindByName, viewTypeOf } from './kind-of-view';
import type { EntryDetails } from './provider';
import { keyOf, type Spot } from './spot';

export function useViewed(spot: Spot, entry: EntryDetails): Viewed | undefined {
  const hubAddress = useHubAddress();
  const { content } = useExplorerOf(spot.deviceId);
  const { name, kind, leadsTo, sizeBytes = 0, changedAt, needsPhone } = entry;
  const isFile = kind === 'file' || leadsTo === 'file';
  const viewKind = isFile && !needsPhone && sizeBytes > 0 ? viewKindByName(name) : undefined;
  const thumbnail = useThumbnail(spot, entry);
  const { data: address } = useQuery({
    queryKey: explorerKeys.address(spot, hubAddress),
    queryFn: () => content.address(spot),
    staleTime: Infinity,
    enabled: viewKind !== undefined,
  });
  if (!viewKind || address === undefined) return undefined;
  return {
    id: [keyOf(spot), changedAt].join(' '),
    name,
    kind: viewKind,
    viewType: viewTypeOf(viewKind),
    sizeBytes,
    address,
    thumbnail,
    readPart: (begin, end, signal) => content.readPart(spot, { begin, end }, signal),
  };
}
