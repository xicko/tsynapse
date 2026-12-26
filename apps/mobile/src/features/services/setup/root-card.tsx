import { Button, Reveal } from '@tsynapse/ui';
import { Text } from 'tamagui';
import type { PhoneRoot, RootState } from 'tsynapse-native';

import { explains } from '@/explained/explained-sheet';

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
    <StepFrame title="Let root do all of this" done={rootIsOn(root)} onInfo={explains('root')}>
      <Text color="$textMuted">Your root app asks you once.</Text>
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
