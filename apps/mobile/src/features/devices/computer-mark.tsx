import { PlatformIcon } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View } from 'tamagui';

import { Character, smallSizes, type SmallSize } from './characters/character';
import { characterOf } from './characters/characters';
import { useIsGlad } from './characters/gladness';
import { stateWhile } from './characters/poses';
import { useLookOf } from './devices-queries';

const systemSizes = { row: 12, line: 10 } as const satisfies Record<SmallSize, number>;

type MarkProps = {
  readonly id: string;
  readonly os?: string | undefined;
  readonly place?: SmallSize;
  readonly isAtWork?: boolean;
  readonly moves?: boolean;
};

type RoomProps = { readonly place: SmallSize; readonly children?: ReactNode };

function Room({ place, children }: RoomProps) {
  const side = smallSizes[place];
  return (
    <View shrink={0} width={side} height={side} items="center" justify="center">
      {children}
    </View>
  );
}

export function ComputerMark({ id, os, place = 'row', isAtWork = false, moves = true }: MarkProps) {
  const { data: look, isPending } = useLookOf(id);
  const isGlad = useIsGlad(id);
  const character = characterOf(look?.character);
  if (!look || !character) {
    if (os === undefined && !isPending) return null;
    return <Room place={place}>{os ? <PlatformIcon platform={os} /> : null}</Room>;
  }
  const state = stateWhile({ ...look, isGlad, isAtWork });
  const isStanding = state === 'online' || state === 'inUse';
  return (
    <Room place={place}>
      <Character
        character={character}
        state={state}
        small={place}
        moves={moves || state !== 'online'}
        asleepSince={look.asleepSince}
      />
      {os ? (
        <View position="absolute" r="$-1.5" b={0}>
          <PlatformIcon platform={os} size={systemSizes[place]} />
        </View>
      ) : null}
    </Room>
  );
}
