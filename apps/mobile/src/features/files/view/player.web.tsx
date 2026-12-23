import { useThemeName } from 'tamagui';

import type { PlayerProps } from './player-props';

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
      style={{ width: '100%', height, background: 'black' }}
      onError={onFailed}
    />
  );
}
