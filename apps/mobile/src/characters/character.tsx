import { scale, useAwake } from '@tsynapse/ui';
import { PixelRatio } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { characters, rowsOf, type CharacterOption } from './characters';
import { poseOf } from './goofy';
import type { CharacterState } from './poses';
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
  readonly asleepSince?: string | undefined;
  readonly comesClose?: boolean;
};

export function Character({
  character,
  state,
  size = cellPixels,
  small,
  moves = true,
  asleepSince,
  comesClose = false,
}: CharacterProps) {
  const isAwake = useAwake();
  const isCalm = useReducedMotion();
  const { cells, phaseOf } = poseOf(character.goofy, state, {
    asleepSince,
    plays: small ? 'nothing' : comesClose ? 'close' : 'far',
  });
  const mayMove = moves && isAwake && !isCalm;
  return (
    <View aria-hidden pointerEvents="none" testID={`${character.name} ${state}`}>
      <Sprite
        source={character.source}
        rows={rowsOf(character)}
        cells={cells}
        size={small ? smallSizes[small] : sharpSize(size, PixelRatio.get())}
        smooth={small !== undefined}
        phase={phaseOf(characters.indexOf(character))}
        moves={mayMove && cells.length > 1}
      />
    </View>
  );
}
