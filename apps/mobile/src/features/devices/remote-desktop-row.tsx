import type { Device } from '@tsynapse/api';
import { ScreenShare } from '@tamagui/lucide-icons';
import { Reveal, Row } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';
import { YStack } from 'tamagui';

import { useWantedScreenStore } from './open-device';
import { openRemoteDesktop, remoteDesktopOf, useWaysToScreens } from './remote-desktop';
import { canBeWoken } from './waking/can-be-woken';
import { useWakeThen } from './waking/use-wake-then';
import { captionOf } from './waking/wake-then-button';
import { WakingNote } from './waking/waking-note';

const title = 'Open Remote Desktop';

const onceDrawn = (act: () => void) => () => void Promise.resolve().then(act);

type RemoteDesktopRowProps = {
  readonly device: Device;
};

export function RemoteDesktopRow({ device }: RemoteDesktopRowProps) {
  const isWanted = useWantedScreenStore(({ deviceId }) => deviceId === device.id);
  const remoteDesktop = remoteDesktopOf(device, useWaysToScreens());
  const open = () => {
    if (remoteDesktop) void openRemoteDesktop(remoteDesktop);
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
    useWantedScreenStore.setState({ deviceId: undefined });
    if (canBeWoken(device)) waking.begin();
  });
  useEffect(() => {
    if (isWanted) start();
  }, [isWanted]);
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
