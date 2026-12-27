import type { Clip, ClipPicture } from '@tsynapse/api';
import { Copy, Eye, Trash2 } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { memo, useState } from 'react';

import { FileBadge } from '@/features/files/file-badge';
import { formatBytes } from '@/features/files/file-facts';
import { PictureViewer } from '@/features/files/view/picture-viewer';
import { useHubAddress } from '@/hub/use-hub-address';

import { clipAddress } from './clip-picture';
import { useDeleteClip } from './clip-queries';
import { factsOf } from './clip-text';
import { TextRow } from './text-row';
import { useCopyPicture } from './use-copy-picture';

const name = 'Copied picture';

type PictureRowProps = {
  readonly clip: Clip;
  readonly picture: ClipPicture;
  readonly device: string;
  readonly now: number;
};

export const PictureRow = memo(function PictureRow(props: PictureRowProps) {
  const { clip, picture, device, now } = props;
  const { id } = clip;
  const hubAddress = useHubAddress();
  const remove = useDeleteClip();
  const { mutate: copy, isPending: isCopying } = useCopyPicture(clip, picture);
  const [open, setOpen] = useState(false);
  const shown = `Picture, ${formatBytes(picture.sizeBytes)}`;
  const actions: readonly MenuItem[] = [
    { name: 'copy', label: 'Copy', icon: Copy, run: () => copy() },
    { name: 'show', label: 'Show', icon: Eye, run: () => setOpen(true) },
    {
      name: 'delete',
      label: 'Delete',
      icon: Trash2,
      danger: true,
      run: () => remove(id, name),
    },
  ];
  return (
    <>
      <TextRow
        title={name}
        label={shown}
        shown={shown}
        facts={factsOf(clip, device, now)}
        actions={actions}
        busy={isCopying}
        leading={
          <FileBadge
            name=""
            mediaType={picture.mediaType}
            picture={clipAddress(hubAddress, id, 'thumbnail')}
            isShortLived
          />
        }
        onPress={() => copy()}
      />
      {open ? (
        <PictureViewer
          address={clipAddress(hubAddress, id, 'picture')}
          name={name}
          isShortLived
          onClose={() => setOpen(false)}
        />
      ) : null}
    </>
  );
});
