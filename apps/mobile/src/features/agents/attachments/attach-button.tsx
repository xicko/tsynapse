import { Camera, File, Images, Paperclip } from '@tamagui/lucide-icons';
import { Button, showMenu, showToast, type MenuItem } from '@tsynapse/ui';

import { mostAttachments } from './attachment';
import { CameraRefusedError } from './on-device/camera-refused-error';
import { offersCamera, pickFiles, pickPhotos, takePhoto } from './on-device/pick';
import type { Picked } from './on-device/types';

type AttachButtonProps = {
  readonly look?: 'ghost' | 'secondary';
  readonly count: number;
  readonly onPicked: (picked: readonly Picked[]) => void;
};

const title = 'Add pictures or files';

export function AttachButton({ look = 'secondary', count, onPicked }: AttachButtonProps) {
  const room = mostAttachments - count;
  const blocked = room > 0 ? undefined : `Up to ${mostAttachments} go at once`;
  const choose = async (pick: () => Promise<readonly Picked[]>) => {
    try {
      const picked = await pick();
      if (picked.length > 0) onPicked(picked);
    } catch (cause) {
      const known = cause instanceof CameraRefusedError;
      const message = known ? cause.message : 'This device could not open what you chose.';
      showToast({ title: 'Nothing was added', message, tone: 'error' });
    }
  };
  const item = (
    name: string,
    label: string,
    icon: typeof File,
    pick: () => Promise<readonly Picked[]>,
  ): MenuItem => ({ name, label, icon, blocked, run: () => void choose(pick) });
  const items = [
    item('photos', 'Photos', Images, () => pickPhotos(room)),
    ...(offersCamera() ? [item('camera', 'Camera', Camera, takePhoto)] : []),
    item('files', 'Files', File, pickFiles),
  ];
  return (
    <Button
      aria-label={title}
      aria-haspopup="menu"
      look={look}
      width={44}
      p={0}
      icon={<Paperclip size={20} {...(look === 'ghost' ? { color: '$textMuted' } : {})} />}
      onPress={(event) => showMenu(title, items, event)}
    />
  );
}
