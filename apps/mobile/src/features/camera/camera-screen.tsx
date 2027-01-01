import { t } from '@lingui/core/macro';
import type { Camera, Device } from '@tsynapse/api';
import { CameraOff, Camera as CameraIcon } from '@tamagui/lucide-icons';
import { colorsOf, scale, shadow, SmoothHeight, Swap } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { useLocalSearchParams } from 'expo-router';
import { useRef, useState } from 'react';
import { Platform } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { Theme, View } from 'tamagui';

import { pageEdge } from '@/components/page-column';
import { useDevice } from '@/features/devices/devices-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useContentSize } from '@/navigation/layout-store';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';
import { useThemeStore } from '@/theme/theme-store';

import { CameraPanel } from './camera-panel';
import { useCameras } from './camera-queries';
import { keepCamera, lastCamera } from './last-camera';
import { useCamera } from './use-camera';
import type { PictureCommand, PictureHandle } from './view/picture-types';
import PictureView from './view/picture-view';

const webView = {
  style: { flex: 1, backgroundColor: 'transparent' },
  scrollEnabled: false,
  bounces: false,
  automaticallyAdjustContentInsets: false,
  contentInsetAdjustmentBehavior: 'never',
} as const;

const inFront = { position: 'absolute', inset: 0, items: 'center', justify: 'center' } as const;
const cardWidth = scale.width.narrow;
const corner = scale.radius[5];

const beside = { position: 'absolute', t: 0, l: 0, width: cardWidth, p: '$4' } as const;
const below = {} as const;
const cardCorners = { rounded: '$5' } as const;
const sheetCorners = { borderTopLeftRadius: '$5', borderTopRightRadius: '$5' } as const;

function chosenFrom(cameras: readonly Camera[], wanted: string | undefined): Camera | undefined {
  return (
    cameras.find(({ id }) => id === wanted) ?? cameras.find(({ isPhone }) => !isPhone) ?? undefined
  );
}

function CameraPage({ device }: { readonly device: Device }) {
  const { id: deviceId, displayName } = device;
  const nodes = useNodes();
  const isUnknown = useTellMissing(nodes, t`computers`);
  const isThere = isUnknown || nodes.data?.find(({ id }) => id === deviceId)?.connected === true;
  const query = useCameras(deviceId, isThere);
  const [wanted, setWanted] = useState(() => lastCamera(deviceId));
  const camera = chosenFrom(query.data?.items ?? [], wanted);
  const player = useRef<PictureHandle>(null);
  const [run] = useState(() => (command: PictureCommand) => player.current?.run?.(command));
  const look = useCamera(deviceId, run);
  const color = useThemeStore((state) => state.color);
  const isBeside = useContentSize().width >= scale.width.wide + cardWidth / 2;
  const { bottom } = useSafeAreaInsets();
  const { kind } = look.state;
  const isBusy = kind === 'opening' || kind === 'waiting';
  const hasNone = (query.data && !camera) || query.data?.lacks !== undefined;
  const Icon = !isThere || hasNone ? CameraOff : CameraIcon;

  const choose = (cameraId: string) => {
    setWanted(cameraId);
    keepCamera(deviceId, cameraId);
    if (kind === 'live' || isBusy) look.look(cameraId);
  };

  return (
    <View flex={1}>
      <Theme name="dark">
        <View flex={1} minH={0} mb={isBeside ? 0 : -corner}>
          <PictureView
            ref={player}
            dom={webView}
            fillsWindow={Platform.OS !== 'web'}
            label={t`Camera of ${displayName}`}
            ground={colorsOf('dark', color).background}
            corner={isBeside ? corner : 0}
            left={isBeside ? cardWidth : 0}
            onFit={look.fit}
          />
          <View {...inFront} l={isBeside ? cardWidth : 0} pointerEvents="none">
            <Swap at={isBusy ? 'busy' : kind === 'live' ? 'live' : 'off'}>
              {isBusy ? (
                <Waiting label={t`Opening the camera…`} wordless />
              ) : kind === 'live' ? null : (
                <Icon size={scale.icon.large} color="$textMuted" />
              )}
            </Swap>
          </View>
        </View>
      </Theme>
      <View {...(isBeside ? beside : below)}>
        <View {...(isBeside ? cardCorners : sheetCorners)} bg="$raised" boxShadow={shadow.raised}>
          <SmoothHeight>
            <View p="$4" pb={isBeside ? '$4' : pageEdge + bottom}>
              <CameraPanel
                device={device}
                isThere={isThere}
                query={query}
                camera={camera}
                look={look}
                onChoose={choose}
              />
            </View>
          </SmoothHeight>
        </View>
      </View>
    </View>
  );
}

export function CameraScreen() {
  const { deviceId } = useLocalSearchParams<{ deviceId: string }>();
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={useDevice(deviceId)}
        loading={t`Loading the device…`}
        failed={t`Could not load the device`}
      >
        {(device) => <CameraPage key={device.id} device={device} />}
      </QueryView>
    </View>
  );
}
