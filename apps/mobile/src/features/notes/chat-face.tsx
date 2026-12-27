import { Users } from '@tamagui/lucide-icons';
import { oneOff } from '@tsynapse/ui';
import { View } from 'tamagui';

import { DeviceFace } from '@/features/devices/device-face';

import type { ChatPlace } from './chat-places';

export const chatFaceSize = oneOff(32, 'as large as beside a message');
const iconPart = 0.75;

type ChatFaceProps = { readonly place: ChatPlace; readonly size: number };

export function ChatFace({ place, size }: ChatFaceProps) {
  if (place.deviceId !== undefined) return <DeviceFace device={place.device} size={size} />;
  return (
    <View aria-hidden width={size} height={size} items="center" justify="center">
      <Users size={Math.round(size * iconPart)} color="$textMuted" />
    </View>
  );
}
