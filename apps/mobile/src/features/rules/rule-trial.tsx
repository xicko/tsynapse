import { t } from '@lingui/core/macro';
import type { RuleTrial } from '@tsynapse/api';
import { Check, X } from '@tamagui/lucide-icons';
import { Problem, scale, Spoken, Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

type StepProps = { readonly step: RuleTrial['steps'][number] };

function Step({ step: { text, problem } }: StepProps) {
  const Icon = problem ? X : Check;
  return (
    <XStack gap="$2" items="flex-start">
      <View shrink={0}>
        <Icon size={scale.icon.standard} color={problem ? '$danger' : '$successText'} />
      </View>
      <YStack flex={1} minW={0}>
        <Text fontSize="$3">{text}</Text>
        {problem ? <Problem lasts>{problem}</Problem> : null}
      </YStack>
    </XStack>
  );
}

export function TrialResult({ trial }: { readonly trial: RuleTrial }) {
  const { works, problem, steps } = trial;
  return (
    <Spoken role="status" gap="$2" p="$3" rounded="$4" bg="$background">
      <Text fontSize="$3" fontWeight="600">
        {works ? t`This would work now` : t`This would not work now`}
      </Text>
      {problem ? <Problem lasts>{problem}</Problem> : null}
      {steps.map((step, index) => (
        <Step key={index} step={step} />
      ))}
      <Text fontSize="$2" color="$textMuted">
        {t`Only tried. Nothing was done.`}
      </Text>
    </Spoken>
  );
}
