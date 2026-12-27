import { t } from '@lingui/core/macro';
import { Reveal } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';
import { canBeWoken } from '@/features/devices/waking/can-be-woken';
import { useWakeThen } from '@/features/devices/waking/use-wake-then';
import { WakeThenButton } from '@/features/devices/waking/wake-then-button';
import { WakingNote } from '@/features/devices/waking/waking-note';

import type { FileTarget } from './use-recipients';

type WakeOfferProps = {
  readonly computer: Pick<FileTarget, 'id' | 'connected'> | undefined;
  readonly inGap: '$2' | '$4';
  readonly then: string;
  readonly send?: {
    readonly about: string;
    readonly sent: boolean;
    readonly ready: boolean;
    readonly go: () => void;
  };
};

export function WakeOffer({ computer, inGap, then, send }: WakeOfferProps) {
  const { data: devices } = useDevices();
  const device = devices?.find(({ id }) => id === computer?.id);
  const isThere = computer?.connected === true;
  const waking = useWakeThen({
    computers: device ? [device.id] : [],
    isReady: () => isThere && send?.ready !== false,
    about: `${computer?.id} ${send?.about}`,
    here: !send?.sent,
    then,
    ...(send ? { go: send.go } : {}),
  });
  const { names } = waking;
  const offered = waking.waiting || (canBeWoken(device) && !isThere);
  return (
    <Reveal open={offered || waking.note !== undefined} inGap={inGap}>
      <YStack gap="$2">
        {offered ? (
          <WakeThenButton
            waking={waking}
            wake={send ? t`Wake ${names} and send` : t`Wake ${names}`}
            join={send && t`Send when it is on`}
          />
        ) : null}
        <WakingNote waking={waking} />
      </YStack>
    </Reveal>
  );
}
