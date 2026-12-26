import { oneOff } from '@tsynapse/ui';
import { useThemeName } from 'tamagui';

import type { PlayerProps } from './player-props';

const besideTheFilm = oneOff('black', 'the bars beside a film are black everywhere');

export function Player({ address, kind, height, onFailed }: PlayerProps) {
  const colorScheme = useThemeName().startsWith('dark') ? 'dark' : 'light';
  if (kind === 'sound') {
    const style = { width: '100%', colorScheme };
    return <audio src={address} controls autoPlay style={style} onError={onFailed} />;
  }
  return (
    <video
      src={address}
      controls
      autoPlay
      playsInline
      style={{ width: '100%', height, background: besideTheFilm }}
      onError={onFailed}
    />
  );
}
