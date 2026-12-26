import { useAwake } from '@tsynapse/ui';
import { PixelRatio } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { characters, type CharacterOption } from './characters';
import { poses, type CharacterState } from './poses';
import { Sprite } from './sprite';
import { cellPixels, sharpSize } from './sprite-sheet';

type CharacterProps = {
  readonly character: CharacterOption;
  readonly state: CharacterState;
  readonly size?: number;
  readonly moves?: boolean;
};

export function Character({ character, state, size = cellPixels, moves = true }: CharacterProps) {
  const isAwake = useAwake();
  const isCalm = useReducedMotion();
  const { cells, startOf } = poses[state];
  const mayMove = moves && isAwake && !isCalm;
  return (
    <View aria-hidden pointerEvents="none">
      <Sprite
        source={character.source}
        cells={cells}
        size={sharpSize(size, PixelRatio.get())}
        start={startOf(characters.indexOf(character))}
        moves={mayMove && cells.length > 1}
      />
    </View>
  );
}
