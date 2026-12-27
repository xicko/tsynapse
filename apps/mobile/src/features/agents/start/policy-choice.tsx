import { FieldNote, Reveal, Section, type OnInfo } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { useState, type ReactNode } from 'react';
import { Text, YStack } from 'tamagui';

import { policies, policyAsChoice, warningOf, type ApprovalPolicy } from '../names';

const differs = {
  title: 'As set for each computer and agent',
  explanation: 'The settings differ, and each session follows its own.',
} as const;

type Offered = {
  readonly value: ApprovalPolicy | undefined;
  readonly title: string;
  readonly explanation: string;
};

const asChoice = ({ value, title, explanation }: Offered) => ({ value, label: title, explanation });

type ChosenProps = {
  readonly policy: ApprovalPolicy | undefined;
  readonly onPress: () => void;
};

function Chosen({ policy, onPress }: ChosenProps) {
  const title = policies.find(({ value }) => value === policy)?.title ?? differs;
  const warning = warningOf(policy);
  return (
    <FoldHead
      open={false}
      name={[`What it may do: ${title}.`, warning, 'Choose another'].filter(Boolean).join(' ')}
      onToggle={onPress}
    >
      <Text fontSize="$4" color="$color">
        {title}
      </Text>
      {warning ? (
        <Text fontSize="$2" color="$textMuted">
          {warning}
        </Text>
      ) : null}
    </FoldHead>
  );
}

type PolicyChoiceProps = {
  readonly policy: ApprovalPolicy | undefined;
  readonly onChange: (policy: ApprovalPolicy | undefined) => void;
  readonly offered?: readonly (typeof policies)[number][];
  readonly canDiffer?: boolean;
  readonly folded?: boolean;
  readonly problem?: string | undefined;
  readonly onInfo?: OnInfo;
  readonly children?: ReactNode;
};

export function PolicyChoice({
  policy,
  onChange,
  offered = policies,
  canDiffer = false,
  folded = false,
  problem,
  onInfo,
  children,
}: PolicyChoiceProps) {
  const [open, setOpen] = useState(!folded);
  return (
    <Section label="What it may do" onInfo={onInfo}>
      <YStack>
        <Reveal open={!open}>
          <Chosen policy={policy} onPress={() => setOpen(true)} />
        </Reveal>
        <Reveal open={open} follows>
          <ChoiceList
            label="What it may do"
            choices={[
              { value: undefined, label: differs, gone: !canDiffer },
              ...offered.map(policyAsChoice),
            ]}
            selected={policy}
            onSelect={onChange}
          />
        </Reveal>
      </YStack>
      <FieldNote error={problem} />
      <Reveal open={open} follows inGap="$2">
        <YStack gap="$2">
          {children}
          <Text fontSize="$2" color="$textMuted">
            What you allowed in the settings of the agent on that computer does not ask, unless it
            may only read.
          </Text>
        </YStack>
      </Reveal>
    </Section>
  );
}
