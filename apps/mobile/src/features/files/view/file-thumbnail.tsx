import type { File as HubFile } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';

import { FileBadge } from '../file-badge';
import { thumbnailAddress } from './addresses';

export function FileThumbnail({ file }: { readonly file: HubFile }) {
  const { hubUrl } = useHub();
  const { id, name, mediaType, hasThumbnail } = file;
  return (
    <FileBadge
      name={name}
      mediaType={mediaType}
      picture={hasThumbnail ? thumbnailAddress(hubUrl, id) : undefined}
    />
  );
}
