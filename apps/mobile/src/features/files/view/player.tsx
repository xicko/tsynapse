import { scale } from '@tsynapse/ui';
import { useEventListener } from 'expo';
import { useVideoPlayer, VideoView } from 'expo-video';

import type { PlayerProps } from './player-props';

const soundHeight = scale.size[12];

export function Player({ address, kind, height, onFailed }: PlayerProps) {
  const player = useVideoPlayer(address, (made) => made.play());
  useEventListener(player, 'statusChange', ({ status }) => {
    if (status === 'error') onFailed();
  });
  return (
    <VideoView
      player={player}
      nativeControls
      contentFit="contain"
      style={{ width: '100%', height: kind === 'sound' ? soundHeight : height }}
    />
  );
}
