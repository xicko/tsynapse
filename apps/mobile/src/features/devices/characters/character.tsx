import { scale, useAwake } from '@tsynapse/ui';
import { PixelRatio } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { characters, type CharacterOption } from './characters';
import { poses, type CharacterState } from './poses';
import { Sprite } from './sprite';
import { cellPixels, sharpSize } from './sprite-sheet';

export const smallSizes = { row: scale.size[6], line: scale.size[5] } as const;

export type SmallSize = keyof typeof smallSizes;

type CharacterProps = {
  readonly character: CharacterOption;
  readonly state: CharacterState;
  readonly size?: number;
  readonly small?: SmallSize | undefined;
  readonly moves?: boolean;
};

export function Character({
  character,
  state,
  size = cellPixels,
  small,
  moves = true,
}: CharacterProps) {
  const isAwake = useAwake();
  const isCalm = useReducedMotion();
  const { cells, phaseOf } = poses[state];
  const mayMove = moves && isAwake && !isCalm;
  return (
    <View aria-hidden pointerEvents="none" testID={`${character.name} ${state}`}>
      <Sprite
        source={character.source}
        cells={cells}
        size={small ? smallSizes[small] : sharpSize(size, PixelRatio.get())}
        smooth={small !== undefined}
        phase={phaseOf(characters.indexOf(character))}
        moves={mayMove && cells.length > 1}
      />
    </View>
  );
}
