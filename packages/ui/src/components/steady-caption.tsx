import { useState } from 'react';
import { Button, View } from 'tamagui';

import { FadeIn } from './fade-in';

type SteadyCaptionProps = {
  readonly shown: string;
  readonly others: readonly string[];
};

export function SteadyCaption({ shown, others }: SteadyCaptionProps) {
  const [last, setLast] = useState({ shown, hasChanged: false });
  if (last.shown !== shown) setLast({ shown, hasChanged: true });
  return (
    <View shrink={1} minW={0}>
      <FadeIn key={shown} still={!last.hasChanged}>
        <Button.Text text="center" numberOfLines={1}>
          {shown}
        </Button.Text>
      </FadeIn>
      {others
        .filter((other) => other !== shown)
        .map((other) => (
          <Button.Text key={other} aria-hidden height={0} opacity={0} numberOfLines={1}>
            {other}
          </Button.Text>
        ))}
    </View>
  );
}
