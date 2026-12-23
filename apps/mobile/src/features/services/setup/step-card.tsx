import { CheckCircle2, Circle } from '@tamagui/lucide-icons';
import { Button, Card, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';
import type { BackgroundServices } from 'tsynapse-native';

import { openScreen } from '../open-screen';
import { runRepair } from '../repairs';
import type { FirstStep } from './first-steps';

type StepCardProps = {
  readonly step: FirstStep;
  readonly services: BackgroundServices;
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

export function StepCard({ step, services, done, next, onChanged }: StepCardProps) {
  const [tried, setTried] = useState(false);
  const allow = () => {
    setTried(true);
    runRepair(step.repair, services, onChanged);
  };
  return (
    <Card gap="$0">
      <XStack
        gap="$3"
        items="center"
        role="group"
        aria-label={`${step.title}: ${done ? 'done' : 'to do'}`}
      >
        {done ? <CheckCircle2 color="$successText" /> : <Circle color="$textMuted" />}
        <Text flex={1} fontWeight="600">
          {step.title}
        </Text>
      </XStack>
      <Reveal open={!done}>
        <YStack gap="$3" pt="$3">
          <Text color="$textMuted">{step.reason}</Text>
          <Button look={next ? 'primary' : 'secondary'} onPress={allow}>
            {step.action}
          </Button>
          {tried && step.mayBeRestricted ? <RestrictedHelp services={services} /> : null}
        </YStack>
      </Reveal>
    </Card>
  );
}
