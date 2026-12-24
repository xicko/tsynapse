import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';
import type { BackgroundServices, RootState } from 'tsynapse-native';

import { openScreen } from '../open-screen';
import { runRepair } from '../repairs';
import type { FirstStep } from './first-steps';
import { StepFrame } from './step-frame';

type StepCardProps = {
  readonly step: FirstStep;
  readonly services: BackgroundServices;
  readonly root: RootState | null;
  readonly done: boolean;
  readonly next: boolean;
  readonly onChanged: () => void;
};

function RestrictedHelp({ services }: { readonly services: BackgroundServices }) {
  return (
    <YStack gap="$2">
      <Text fontSize="$2" color="$textMuted">
        If Android called this a restricted setting, open App Info, then the menu at the top right,
        and choose Allow restricted settings. Then open the list again.
      </Text>
      <Button onPress={() => openScreen(services.openAppInfo)}>App Info</Button>
    </YStack>
  );
}

export function StepCard({ step, services, root, done, next, onChanged }: StepCardProps) {
  const [tried, setTried] = useState(false);
  const allow = () => {
    setTried(true);
    runRepair(step.repair, { services, root, onChanged });
  };
  return (
    <StepFrame title={step.title} done={done}>
      <Text color="$textMuted">{step.reason}</Text>
      <Button look={next ? 'primary' : 'secondary'} onPress={allow}>
        {step.action}
      </Button>
      {tried && step.mayBeRestricted ? <RestrictedHelp services={services} /> : null}
    </StepFrame>
  );
}
