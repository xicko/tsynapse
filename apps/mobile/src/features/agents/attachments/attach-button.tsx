import { t } from '@lingui/core/macro';
import { Camera, File, Images, Paperclip, Plus } from '@tamagui/lucide-icons';
import { IconButton, type MenuItem, showMenu, showToast } from '@tsynapse/ui';

import type { QuietSize } from '../sessions/quiet-size';

import { mostAttachments } from './attachment';
import { CameraRefusedError } from './on-device/camera-refused-error';
import { offersCamera, pickFiles, pickPhotos, takePhoto } from './on-device/pick';
import type { Picked } from './on-device/types';

type AttachButtonProps = {
  readonly look?: 'ghost' | 'secondary';
  readonly quiet?: QuietSize;
  readonly count: number;
  readonly onPicked: (picked: readonly Picked[]) => void;
};

const title = t`Add pictures or files`;

const quietLook = ({ side, reach }: QuietSize) =>
  ({
    width: side,
    height: side,
    iconSize: '$icon.standard',
    iconColor: '$textFaint',
    ...reach,
  }) as const;

export function AttachButton({ look = 'secondary', quiet, count, onPicked }: AttachButtonProps) {
  const room = mostAttachments - count;
  const blocked = room > 0 ? undefined : t`Up to ${mostAttachments} can be sent together`;
  const choose = async (pick: () => Promise<readonly Picked[]>) => {
    try {
      const picked = await pick();
      if (picked.length > 0) onPicked(picked);
    } catch (cause) {
      const known = cause instanceof CameraRefusedError;
      const message = known ? cause.message : t`This device could not open what you chose.`;
      showToast({ title: t`Nothing was added`, message, tone: 'error' });
    }
  };
  const item = (
    name: string,
    label: string,
    icon: typeof File,
    pick: () => Promise<readonly Picked[]>,
  ): MenuItem => ({ name, label, icon, blocked, run: () => void choose(pick) });
  const items = [
    item('photos', t`Photos`, Images, () => pickPhotos(room)),
    ...(offersCamera() ? [item('camera', t`Camera`, Camera, takePhoto)] : []),
    item('files', t`Files`, File, pickFiles),
  ];
  return (
    <IconButton
      label={title}
      icon={quiet ? Plus : Paperclip}
      {...(look === 'ghost' ? { iconColor: '$textMuted' as const } : {})}
      {...(quiet ? quietLook(quiet) : {})}
      aria-haspopup="menu"
      look={look}
      onPress={(event) => showMenu(title, items, event)}
    />
  );
}
