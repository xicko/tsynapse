import type { Device } from '@tsynapse/api';
import { View } from 'tamagui';

import { characterOf, rowsOf } from '@/characters/characters';
import { poses } from '@/characters/poses';
import { Sprite } from '@/characters/sprite';

import { kindOf } from './device-facts';
import { pictures } from './device-mark';

const kindPart = 0.75;

type DeviceFaceProps = {
  readonly device: Pick<Device, 'config' | 'os' | 'facts'> | undefined;
  readonly size: number;
};

export function DeviceFace({ device, size }: DeviceFaceProps) {
  const character = characterOf(device?.config.character);
  const kind = device ? kindOf(device) : 'unknown';
  const Kind = pictures[kind];
  return (
    <View
      aria-hidden
      pointerEvents="none"
      testID={`face of ${character?.name ?? kind}`}
      shrink={0}
      width={size}
      height={size}
      items="center"
      justify="center"
    >
      {character ? (
        <Sprite
          source={character.source}
          rows={rowsOf(character)}
          cells={poses.online.cells}
          size={size}
          phase={0}
          moves={false}
          smooth
        />
      ) : (
        <Kind size={Math.round(size * kindPart)} color="$textMuted" />
      )}
    </View>
  );
}
