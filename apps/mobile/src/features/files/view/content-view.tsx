import { t } from '@lingui/core/macro';
import { BookOpen, ExternalLink, Maximize2, Play } from '@tamagui/lucide-icons';
import { Button, faded, focusRingOutside, reachable } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { openAddress } from '@/features/notes/open-address';

import { NotShown } from './not-shown';
import { Picture } from './picture';
import { PictureViewer } from './picture-viewer';
import { Player } from './player';
import { TextView } from './text-view';
import type { Viewed } from './viewed';

const isInBrowser = Platform.OS === 'web';
const highest = 360;
const shareOfWindow = 0.42;

type ShownProps = {
  readonly viewed: Viewed;
  readonly height: number;
  readonly side: 'flex-start' | 'stretch';
  readonly onFailed: () => void;
};

const corner = {
  position: 'absolute',
  r: '$2',
  b: '$2',
  width: '$6',
  height: '$6',
  rounded: '$5',
  bg: '$surface',
  items: 'center',
  justify: 'center',
} as const;

function PictureView({ viewed: { name, address }, height, onFailed }: ShownProps) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <View
        role="button"
        {...reachable}
        aria-label={t`Show ${name} large`}
        height={height}
        bg="$field"
        rounded="$5"
        overflow="hidden"
        cursor="pointer"
        pressStyle={{ opacity: faded.pressed }}
        focusVisibleStyle={focusRingOutside}
        onPress={() => setOpen(true)}
      >
        <Picture address={address} label="" fit="contain" onFailed={onFailed} />
        <View {...corner}>
          <Maximize2 size="$icon.standard" color="$color" />
        </View>
      </View>
      {open ? <PictureViewer address={address} name={name} onClose={() => setOpen(false)} /> : null}
    </>
  );
}

type PlayedProps = ShownProps & { readonly kind: 'video' | 'sound' };

function PlayedView({ viewed, height, kind, side, onFailed }: PlayedProps) {
  const { address, thumbnail } = viewed;
  const [playing, setPlaying] = useState(false);
  const [pictured, setPictured] = useState(true);
  if (kind === 'sound' && !playing) {
    return (
      <Button
        look="outline"
        self={side}
        justify="flex-start"
        icon={Play}
        onPress={() => setPlaying(true)}
      >{t`Play`}</Button>
    );
  }
  return (
    <View
      height={kind === 'video' ? height : 'auto'}
      bg="$field"
      rounded="$5"
      overflow="hidden"
      items="center"
      justify="center"
    >
      {playing ? (
        <Player address={address} kind={kind} height={height} onFailed={onFailed} />
      ) : (
        <>
          {pictured && thumbnail ? (
            <Picture
              address={thumbnail}
              label=""
              fit="contain"
              onFailed={() => setPictured(false)}
            />
          ) : null}
          <Button icon={Play} onPress={() => setPlaying(true)}>{t`Play`}</Button>
        </>
      )}
    </View>
  );
}

type ContentViewProps = {
  readonly viewed: Viewed;
  readonly inRow: boolean;
  readonly onReadHere: (() => void) | undefined;
};

export function ContentView({ viewed, inRow, onReadHere }: ContentViewProps) {
  const { height: windowHeight } = useWindowDimensions();
  const [failedAt, setFailedAt] = useState<string>();
  const { kind, address } = viewed;
  if (!kind) return null;
  if (failedAt === address) {
    return <NotShown onRetry={() => setFailedAt(undefined)} />;
  }
  const side: ShownProps['side'] = inRow ? 'flex-start' : 'stretch';
  const height = Math.min(highest, windowHeight * shareOfWindow);
  const shown = { viewed, height, side, onFailed: () => setFailedAt(address) };
  switch (kind) {
    case 'picture':
      return <PictureView {...shown} />;
    case 'video':
    case 'sound':
      return <PlayedView {...shown} kind={kind} />;
    case 'text':
      return <TextView viewed={viewed} />;
    case 'document': {
      const open = isInBrowser ? () => void openAddress(address) : onReadHere;
      return open ? (
        <Button
          look="outline"
          self={side}
          justify="flex-start"
          icon={isInBrowser ? ExternalLink : BookOpen}
          onPress={open}
        >{t`Open`}</Button>
      ) : null;
    }
  }
}
