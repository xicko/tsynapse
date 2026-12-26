import type { File as HubFile } from '@tsynapse/api';
import { BookOpen, ExternalLink, Maximize2, PanelsTopLeft, Play } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { reachable } from '@/components/reachable';
import { useHubAddress } from '@/hub/use-hub-address';
import { openAddress } from '@/features/notes/open-address';

import { openFilePage } from '../page/open-file-page';
import { thumbnailAddress, viewAddress } from './addresses';
import { NotShown } from './not-shown';
import { Picture } from './picture';
import { PictureViewer } from './picture-viewer';
import { Player } from './player';
import { TextView } from './text-view';
import { viewKindOf } from './view-kind';

const isInBrowser = Platform.OS === 'web';
const highest = 360;
const shareOfWindow = 0.42;

type ShownProps = {
  readonly file: HubFile;
  readonly address: string;
  readonly height: number;
  readonly side: 'flex-start' | 'stretch';
  readonly onFailed: () => void;
};

const corner = {
  position: 'absolute',
  r: '$2',
  b: '$2',
  width: 32,
  height: 32,
  rounded: 16,
  bg: '$surface',
  items: 'center',
  justify: 'center',
} as const;

function PictureView({ file, address, height, onFailed }: ShownProps) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <View
        role="button"
        {...reachable}
        aria-label={`Show ${file.name} large`}
        height={height}
        bg="$field"
        rounded="$5"
        overflow="hidden"
        cursor="pointer"
        pressStyle={{ opacity: 0.85 }}
        focusVisibleStyle={{ outlineWidth: 2, outlineStyle: 'solid', outlineColor: '$accentText' }}
        onPress={() => setOpen(true)}
      >
        <Picture address={address} label="" fit="contain" onFailed={onFailed} />
        <View {...corner}>
          <Maximize2 size={16} color="$color" />
        </View>
      </View>
      {open ? (
        <PictureViewer address={address} name={file.name} onClose={() => setOpen(false)} />
      ) : null}
    </>
  );
}

type PlayedProps = ShownProps & { readonly kind: 'video' | 'sound' };

function PlayedView({ file, address, height, kind, side, onFailed }: PlayedProps) {
  const hubAddress = useHubAddress();
  const [playing, setPlaying] = useState(false);
  const [pictured, setPictured] = useState(file.hasThumbnail ?? false);
  if (kind === 'sound' && !playing) {
    return (
      <Button self={side} justify="flex-start" icon={Play} onPress={() => setPlaying(true)}>
        Play
      </Button>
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
          {pictured ? (
            <Picture
              address={thumbnailAddress(hubAddress, file.id)}
              label=""
              fit="contain"
              onFailed={() => setPictured(false)}
            />
          ) : null}
          <Button look="primary" icon={Play} onPress={() => setPlaying(true)}>
            Play
          </Button>
        </>
      )}
    </View>
  );
}

type FileViewProps = { readonly file: HubFile; readonly inRow: boolean };

export function FileView({ file, inRow }: FileViewProps) {
  const hubAddress = useHubAddress();
  const { height: windowHeight } = useWindowDimensions();
  const [failedAt, setFailedAt] = useState<string>();
  const kind = viewKindOf(file);
  const side: ShownProps['side'] = inRow ? 'flex-start' : 'stretch';
  const address = viewAddress(hubAddress, file.id);
  if (file.isPage) {
    return (
      <Button
        self={side}
        justify="flex-start"
        look="primary"
        icon={PanelsTopLeft}
        onPress={() => void openFilePage(file.id)}
      >
        Open the page
      </Button>
    );
  }
  if (!kind) return null;
  if (failedAt === address) {
    return <NotShown what={kind} onRetry={() => setFailedAt(undefined)} />;
  }
  const height = Math.min(highest, windowHeight * shareOfWindow);
  const shown = { file, address, height, side, onFailed: () => setFailedAt(address) };
  switch (kind) {
    case 'picture':
      return <PictureView {...shown} />;
    case 'video':
    case 'sound':
      return <PlayedView {...shown} kind={kind} />;
    case 'text':
      return <TextView file={file} />;
    case 'document':
      return (
        <Button
          self={side}
          justify="flex-start"
          icon={isInBrowser ? ExternalLink : BookOpen}
          onPress={() => void (isInBrowser ? openAddress(address) : openFilePage(file.id))}
        >
          Open
        </Button>
      );
  }
}
