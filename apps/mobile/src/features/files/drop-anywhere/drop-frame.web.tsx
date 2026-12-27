import { t } from '@lingui/core/macro';
import { FolderDown, Send } from '@tamagui/lucide-icons';
import { scale, Spoken, Text } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';

import { useRecipients } from '../use-recipients';

type Box = {
  readonly left: number;
  readonly top: number;
  readonly width: number;
  readonly height: number;
};

export type Hovered = { readonly targetId?: string; readonly box?: Box };

const wholeWindow = {
  position: 'fixed',
  inset: 0,
  zIndex: scale.zIndex.menu,
  pointerEvents: 'none',
} as const;
const edge = scale.space['1.5'];

function useTargetOf(targetId: string | undefined) {
  const target = useRecipients().find(({ id }) => id === targetId);
  const device = useDevices().data?.find(({ id }) => id === targetId);
  if (target) {
    const { name, connected } = target;
    const label = connected ? t`Send to ${name}` : t`Send to ${name}, as soon as it is back`;
    return { takes: true, label };
  }
  if (!device || device.current) return { takes: false, label: t`Drop to upload` };
  return {
    takes: false,
    label: t`Drop to upload. ${{ name: device.displayName }} takes no files itself`,
  };
}

export function DropFrame({ targetId, box }: Hovered) {
  const { takes, label } = useTargetOf(targetId);
  const Icon = takes ? Send : FolderDown;
  const place =
    takes && box
      ? { l: box.left, t: box.top, width: box.width, height: box.height, rounded: '$5' as const }
      : { l: edge, t: edge, r: edge, b: edge, rounded: '$6' as const };
  return (
    <div style={wholeWindow}>
      <View position="absolute" borderWidth="$line.strong" borderColor="$accentText" {...place} />
      <XStack position="absolute" l={0} r={0} b="$6" justify="center">
        <Spoken
          theme="accent"
          role="status"
          flexDirection="row"
          items="center"
          gap="$2"
          px="$4"
          minH="$true"
          maxW="90%"
          rounded="$7"
          bg="$background"
        >
          <Icon size={scale.icon.standard} color="$color" />
          <Text color="$color" fontWeight="600">
            {label}
          </Text>
        </Spoken>
      </XStack>
    </div>
  );
}
