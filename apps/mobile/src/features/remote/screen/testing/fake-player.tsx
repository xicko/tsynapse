import { act } from '@testing-library/react-native';
import { useEffect, useImperativeHandle, useState } from 'react';
import { View } from 'react-native';

import type { PlayerCommand, PlayerViewEvents, PlayerViewProps } from '../player/player-types';

function createFakePlayer() {
  const commands: PlayerCommand[] = [];
  let latest: PlayerViewProps | undefined;
  return {
    commands,
    run: (command: unknown) => {
      commands.push(command as PlayerCommand);
    },
    update: (props: PlayerViewProps) => {
      latest = props;
    },
    props: () => {
      if (!latest) throw new Error('The screen is not shown yet');
      return latest;
    },
  };
}

type FakePlayer = ReturnType<typeof createFakePlayer>;

const shown = new Set<FakePlayer>();

export function FakePlayerView({ ref, ...props }: PlayerViewProps) {
  const [fake] = useState(createFakePlayer);
  useImperativeHandle(ref, () => ({ run: fake.run }), [fake]);
  useEffect(() => fake.update(props));
  useEffect(() => {
    shown.add(fake);
    fake.props().onReady();
    return () => {
      shown.delete(fake);
    };
  }, [fake]);
  return <View accessible aria-label={props.settings.label} />;
}

export function lastPlayer(): FakePlayer {
  const player = [...shown].at(-1);
  if (!player) throw new Error('No screen is shown');
  return player;
}

export function play(work: (events: PlayerViewEvents) => void) {
  act(() => work(lastPlayer().props()));
}
