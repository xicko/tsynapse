import { Spinner, Text, View, XStack } from 'tamagui';

import { FadeIn } from '../components/fade-in';
import { shortWait } from '../components/pressable';

type WaitingProps = {
  readonly label: string;
  readonly wordless?: boolean;
  readonly atOnce?: boolean;
};

export function Waiting({ label, wordless = false, atOnce = false }: WaitingProps) {
  return (
    <View role="status" aria-busy aria-label={label} shrink={1} minW={0}>
      <FadeIn after={shortWait} still={atOnce}>
        <XStack items="center" gap="$2.5">
          <Spinner aria-hidden size="small" color="$textMuted" />
          {wordless ? null : (
            <Text shrink={1} minW={0} fontSize="$2" color="$textMuted">
              {label}
            </Text>
          )}
        </XStack>
      </FadeIn>
    </View>
  );
}
