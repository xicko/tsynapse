import { View } from 'tamagui';

import { Fading } from './fading';

export type Live = string | undefined;

export function LiveMark({ live }: { readonly live: Live }) {
  if (live === undefined) return null;
  return (
    <View position="absolute" b="$-0.5" r="$-1" pointerEvents="none" aria-hidden>
      <Fading shown={live !== ''} testID="live-dot">
        <View width={8} height={8} rounded="$1" bg="$successText" />
      </Fading>
    </View>
  );
}
