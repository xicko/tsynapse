import type { File as HubFile } from '@tsynapse/api';

import { useHubAddress } from '@/hub/use-hub-address';

import { FileBadge } from '../file-badge';
import { thumbnailAddress } from './addresses';

export function FileThumbnail({ file }: { readonly file: HubFile }) {
  const hubAddress = useHubAddress();
  const { id, name, mediaType, hasThumbnail } = file;
  return (
    <FileBadge
      name={name}
      mediaType={mediaType}
      picture={hasThumbnail ? thumbnailAddress(hubAddress, id) : undefined}
    />
  );
}
