import { t } from '@lingui/core/macro';
import type { Camera, Device } from '@tsynapse/api';
import { Camera as CameraIcon, Eye, X } from '@tamagui/lucide-icons';
import { Button, FadeIn, QuietButton, showMenu, Spoken, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { StopButton } from '@/components/stop-button';
import { useWakeThen } from '@/features/devices/waking/use-wake-then';
import { WakeThenButton } from '@/features/devices/waking/wake-then-button';
import { canBeWoken } from '@/features/devices/waking/can-be-woken';
import { WakingNote } from '@/features/devices/waking/waking-note';
import { formatBytes } from '@/features/files/file-facts';
import { clockTime } from '@/time/format-time';
import { useWaitsForPhone } from '@/hub/phone-wait';
import { useNow } from '@/time/use-now';

import type { useCameras } from './camera-queries';
import { isDenied, useDeniedUntil } from './denials';
import { tellEnding, tellFailure, type Told } from './endings';
import type { CameraLook } from './use-camera';

type CameraPanelProps = {
  readonly device: Device;
  readonly isThere: boolean;
  readonly query: ReturnType<typeof useCameras>;
  readonly camera: Camera | undefined;
  readonly look: CameraLook;
  readonly onChoose: (cameraId: string) => void;
};

function useLiveWords({ endsAt, used }: CameraLook, name: string): Told {
  const now = useNow();
  const until = endsAt ? t`until ${clockTime(endsAt, now)}` : undefined;
  const detail = [name, used > 0 ? formatBytes(used) : undefined, until];
  return { title: t`Live`, detail: detail.filter(Boolean).join(' · ') };
}

function wordsBefore({ query, camera, isThere, device }: CameraPanelProps): Told {
  const name = device.displayName;
  if (!isThere) return { title: t`${name} is offline`, detail: t`Its camera is off.` };
  if (query.data?.lacks) return tellEnding(query.data.lacks, name);
  if (query.error && !query.data) return tellFailure(query.error, name);
  if (query.data && !camera) {
    return { title: t`No camera`, detail: t`${name} has none that tsynapse can use.` };
  }
  return { title: name, detail: t`It shows a message while you look.` };
}

type Denied = { readonly deniedUntil: number | undefined };

function tellDenial(until: number, now: number): Told {
  return {
    title: t`Your phone said no`,
    detail: t`You can ask again from ${clockTime(until, now)}.`,
  };
}

function useWords(props: CameraPanelProps & Denied): Told {
  const { look, device, deniedUntil } = props;
  const isAsking = useWaitsForPhone();
  const now = useNow();
  const name = device.displayName;
  const live = useLiveWords(look, name);
  switch (look.state.kind) {
    case 'live':
      return live;
    case 'opening':
      if (isAsking) {
        return { title: t`Waiting for your phone`, detail: t`Allow it there to see the camera.` };
      }
      return { title: t`Opening the camera…`, detail: name };
    case 'waiting':
      return { title: t`Connection lost, trying again…`, detail: name };
    case 'taken':
      return { title: t`Open in another window`, detail: t`This device looks there now.` };
    case 'failed':
    case 'idle':
      if (deniedUntil !== undefined) return tellDenial(deniedUntil, now);
      if (look.state.kind === 'idle' || isDenied(look.state.error)) return wordsBefore(props);
      return tellFailure(look.state.error, name);
  }
}

type ChoiceProps = Pick<CameraPanelProps, 'camera' | 'onChoose'> & {
  readonly cameras: readonly Camera[];
};

function CameraChoice({ cameras, camera, onChoose }: ChoiceProps) {
  const label = t`Camera`;
  const shown = camera?.name ?? t`Choose a camera`;
  const items = cameras.map(({ id, name }) => ({
    name: id,
    label: name,
    chosen: id === camera?.id,
    run: () => onChoose(id),
  }));
  return (
    <FadeIn>
      <XStack mx="$-2">
        <QuietButton
          icon={CameraIcon}
          aria-label={`${label}: ${shown}`}
          onPress={(pressed) => showMenu(label, items, pressed)}
        >
          {shown}
        </QuietButton>
      </XStack>
    </FadeIn>
  );
}

function Wake({ device }: { readonly device: Device }) {
  const waking = useWakeThen({
    computers: [device.id],
    isReady: () => device.online,
    about: device.id,
    here: true,
  });
  if (!canBeWoken(device) && !waking.waiting) return null;
  return (
    <YStack gap="$3">
      <WakingNote waking={waking} />
      <WakeThenButton waking={waking} wake={t`Wake it`} />
    </YStack>
  );
}

function MainButton(props: CameraPanelProps & Denied) {
  const { device, isThere, query, camera, look, deniedUntil } = props;
  const { kind } = look.state;
  const size = { height: '$8' } as const;
  if (kind === 'opening') {
    return <Button {...size} look="outline" icon={X} onPress={look.stop}>{t`Cancel`}</Button>;
  }
  if (kind === 'live' || kind === 'waiting') {
    return <StopButton {...size} label={t`Stop the camera`} onPress={look.stop} />;
  }
  if (!isThere) return <Wake device={device} />;
  if (query.data?.lacks || (query.error && !query.data) || (query.data && !camera)) {
    return (
      <Button {...size} look="outline" busy={query.isFetching} onPress={() => void query.refetch()}>
        {t`Try again`}
      </Button>
    );
  }
  if (deniedUntil !== undefined) return null;
  return (
    <Button
      {...size}
      look="primary"
      icon={Eye}
      disabled={!camera}
      onPress={() => (camera ? look.look(camera.id) : undefined)}
    >
      {t`Look`}
    </Button>
  );
}

export function CameraPanel(props: CameraPanelProps) {
  const { query, camera, isThere, device, onChoose } = props;
  const deniedUntil = useDeniedUntil(device.id, camera?.id, useNow());
  const { title, detail } = useWords({ ...props, deniedUntil });
  const cameras = query.data?.items ?? [];
  return (
    <YStack gap="$3">
      <Spoken role="status" minH="$8" justify="center">
        <Text fontSize="$5" fontWeight="600" numberOfLines={2}>
          {title}
        </Text>
        <Text fontSize="$2" color="$textMuted" fontVariant={['tabular-nums']}>
          {detail}
        </Text>
      </Spoken>
      {isThere && cameras.length > 1 ? (
        <CameraChoice cameras={cameras} camera={camera} onChoose={onChoose} />
      ) : null}
      <MainButton {...props} deniedUntil={deniedUntil} />
    </YStack>
  );
}
