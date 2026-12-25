import type { Device } from '@tsynapse/api';
import { ScreenShare } from '@tamagui/lucide-icons';
import { Reveal, Row } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';
import { YStack } from 'tamagui';

import { useHubAddress } from '@/hub/use-hub-address';

import { openRemoteDesktop, remoteDesktopOf } from './remote-desktop';
import { canBeWoken } from './waking/can-be-woken';
import { useWakeThen } from './waking/use-wake-then';
import { captionOf } from './waking/wake-then-button';
import { WakingNote } from './waking/waking-note';

const title = 'Open Remote Desktop';

const onceDrawn = (act: () => void) => () => void Promise.resolve().then(act);

type RemoteDesktopRowProps = {
  readonly device: Device;
  readonly leave: () => Promise<unknown>;
  readonly startsNow: boolean;
};

export function RemoteDesktopRow({ device, leave, startsNow }: RemoteDesktopRowProps) {
  const remoteDesktop = remoteDesktopOf(device, useHubAddress());
  const open = () => {
    if (remoteDesktop) void leave().then(() => openRemoteDesktop(remoteDesktop));
  };
  const waking = useWakeThen({
    computers: [device.id],
    isReady: () => device.online,
    about: device.id,
    here: true,
    then: 'Then its screen opens by itself.',
    go: onceDrawn(open),
  });
  const start = useEffectEvent(() => {
    if (startsNow && canBeWoken(device)) waking.begin();
  });
  useEffect(() => start(), []);
  if (!remoteDesktop) return null;
  const sleeps = waking.waiting || canBeWoken(device);
  return (
    <YStack>
      <Row
        title={
          sleeps
            ? captionOf(waking, 'Wake and open Remote Desktop', `${title} when it is on`)
            : title
        }
        icon={ScreenShare}
        busy={waking.waiting}
        onPress={sleeps ? waking.begin : open}
      />
      <Reveal open={waking.note !== undefined}>
        <YStack bg="$surface" px="$4" pb="$3">
          <WakingNote waking={waking} />
        </YStack>
      </Reveal>
    </YStack>
  );
}
