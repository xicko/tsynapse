import { FieldNote, Reveal, Section } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text, YStack } from 'tamagui';

import { policies, type ApprovalPolicy } from '../names';

import { ChoiceRow } from './choice-row';

type PolicyChoiceProps = {
  readonly policy: ApprovalPolicy | undefined;
  readonly onChange: (policy: ApprovalPolicy | undefined) => void;
  readonly offered?: readonly (typeof policies)[number][];
  readonly canDiffer?: boolean;
  readonly problem?: string | undefined;
  readonly children?: ReactNode;
};

export function PolicyChoice({
  policy,
  onChange,
  offered = policies,
  canDiffer = false,
  problem,
  children,
}: PolicyChoiceProps) {
  return (
    <Section label="What it may do">
      <YStack role="radiogroup" aria-label="What it may do">
        <Reveal open={canDiffer}>
          <ChoiceRow
            kind="radio"
            label="As set for each computer and agent"
            explanation="The settings differ for the ones you picked, and each session follows its own."
            chosen={policy === undefined}
            onPress={() => onChange(undefined)}
          />
        </Reveal>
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
      <FieldNote error={problem} />
      {children}
      <Text fontSize="$2" color="$textMuted">
        What you allowed in the settings of the agent on that computer does not ask, unless it may
        only read.
      </Text>
    </Section>
  );
}
