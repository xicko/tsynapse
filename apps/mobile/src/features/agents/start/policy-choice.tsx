import { Section } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { policies, type ApprovalPolicy } from '../names';

import { ChoiceRow } from './choice-row';

type PolicyChoiceProps = {
  readonly policy: ApprovalPolicy;
  readonly onChange: (policy: ApprovalPolicy) => void;
  readonly offered?: readonly (typeof policies)[number][];
};

export function PolicyChoice({ policy, onChange, offered = policies }: PolicyChoiceProps) {
  return (
    <Section label="What it may do">
      <YStack role="radiogroup" aria-label="What it may do">
        {offered.map(({ value, title, explanation }) => (
          <ChoiceRow
            key={value}
            kind="radio"
            label={title}
            explanation={explanation}
            chosen={value === policy}
            onPress={() => onChange(value)}
          />
        ))}
      </YStack>
      <Text fontSize="$2" color="$textMuted">
        What you allowed in the settings of the agent on that computer does not ask, unless it may
        only read.
      </Text>
    </Section>
  );
}
