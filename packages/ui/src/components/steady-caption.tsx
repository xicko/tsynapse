import { Button, View } from 'tamagui';

import { Swap } from './swap';

type SteadyCaptionProps = {
  readonly shown: string;
  readonly others: readonly string[];
};

export function SteadyCaption({ shown, others }: SteadyCaptionProps) {
  return (
    <View shrink={1} minW={0}>
      <Swap at={shown}>
        <Button.Text text="center" numberOfLines={1}>
          {shown}
        </Button.Text>
      </Swap>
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
