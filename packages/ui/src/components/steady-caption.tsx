import type { ComponentType } from 'react';
import { View, XStack } from 'tamagui';

import { inOneLineOrTwo } from './button';
import { ButtonWords, pictureSize } from './button-parts';
import { Swap } from './swap';

const besideThePicture = 0.66 * pictureSize;

type Picture = ComponentType<{ readonly size: number; readonly color: '$color' }>;

type CaptionProps = {
  readonly picture: Picture | undefined;
  readonly children: string;
};

type SteadyCaptionProps = {
  readonly shown: string;
  readonly others: readonly string[];
  readonly icon?: Picture;
};

function Caption({ picture: Shown, children }: CaptionProps) {
  return (
    <XStack items="center" justify="center" gap={besideThePicture}>
      {Shown ? (
        <View shrink={0}>
          <Shown size={pictureSize} color="$color" />
        </View>
      ) : null}
      <ButtonWords shrink={1} {...inOneLineOrTwo()}>
        {children}
      </ButtonWords>
    </XStack>
  );
}

export function SteadyCaption({ shown, others, icon }: SteadyCaptionProps) {
  return (
    <View shrink={1} minW={0}>
      <Swap at={shown}>
        <Caption picture={icon}>{shown}</Caption>
      </Swap>
      {others
        .filter((other) => other !== shown)
        .map((other) => (
          <View key={other} aria-hidden height={0} opacity={0} overflow="hidden">
            <Caption picture={icon}>{other}</Caption>
          </View>
        ))}
    </View>
  );
}
