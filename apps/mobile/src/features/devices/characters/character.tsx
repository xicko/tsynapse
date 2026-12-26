import { useAwake } from '@tsynapse/ui';
import { PixelRatio } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { characters, type CharacterOption } from './characters';
import { poses, type CharacterState } from './poses';
import { Sprite } from './sprite';
import { cellPixels, sharpSize } from './sprite-sheet';

const beatsApart = 7;

type CharacterProps = {
  readonly character: CharacterOption;
  readonly state: CharacterState;
  readonly size?: number;
  readonly moves?: boolean;
};

export function Character({ character, state, size = cellPixels, moves = true }: CharacterProps) {
  const isAwake = useAwake();
  const isCalm = useReducedMotion();
  return (
    <View aria-hidden pointerEvents="none">
      <Sprite
        source={character.source}
        cells={poses[state]}
        size={sharpSize(size, PixelRatio.get())}
        start={characters.indexOf(character) * beatsApart}
        moves={moves && isAwake && !isCalm}
      />
    </View>
  );
}
