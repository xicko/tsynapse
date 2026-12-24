import { Button, Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';
import type { PhoneRoot, RootState } from 'tsynapse-native';

import { whatRootDoes } from '../root/root-texts';
import { rootIsOn, useRootSwitch } from '../root/use-root';
import { StepFrame } from './step-frame';

type RootCardProps = {
  readonly phoneRoot: PhoneRoot;
  readonly root: RootState;
};

export function RootCard({ phoneRoot, root }: RootCardProps) {
  const { turnOn, isAsking, problem } = useRootSwitch(phoneRoot);
  const note = isAsking ? 'Waiting for root. Your root app may ask you.' : problem;
  return (
    <StepFrame title="Let root do all of this" done={rootIsOn(root)}>
      <Text color="$textMuted">{whatRootDoes}</Text>
      <Button look="primary" disabled={isAsking} onPress={turnOn}>
        Use root
      </Button>
      <Reveal open={note !== undefined} inGap="$3">
        <Text aria-live="polite" fontSize="$2" color="$color">
          {note}
        </Text>
      </Reveal>
    </StepFrame>
  );
}
