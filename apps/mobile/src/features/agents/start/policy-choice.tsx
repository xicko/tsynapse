import { ChevronDown } from '@tamagui/lucide-icons';
import { Button, FieldNote, Reveal, Section } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { Text, View, XStack, YStack } from 'tamagui';

import { policies, type ApprovalPolicy } from '../names';

import { ChoiceRow } from './choice-row';

const differs = {
  title: 'As set for each computer and agent',
  explanation: 'The settings differ for the ones you picked, and each session follows its own.',
} as const;

type ChosenProps = {
  readonly policy: ApprovalPolicy | undefined;
  readonly onPress: () => void;
};

function Chosen({ policy, onPress }: ChosenProps) {
  const { title, explanation } = policies.find(({ value }) => value === policy) ?? differs;
  return (
    <Button
      look="ghost"
      height="auto"
      minH={44}
      p="$2"
      justify="flex-start"
      aria-label={`What it may do: ${title}. ${explanation} Choose another`}
      aria-expanded={false}
      onPress={onPress}
    >
      <XStack flex={1} minW={0} items="center" gap="$3">
        <YStack flex={1} minW={0}>
          <Text text="left" fontSize="$4" color="$color">
            {title}
          </Text>
          <Text text="left" fontSize="$2" color="$textMuted">
            {explanation}
          </Text>
        </YStack>
        <View shrink={0}>
          <ChevronDown size={18} color="$textMuted" />
        </View>
      </XStack>
    </Button>
  );
}

type PolicyChoiceProps = {
  readonly policy: ApprovalPolicy | undefined;
  readonly onChange: (policy: ApprovalPolicy | undefined) => void;
  readonly offered?: readonly (typeof policies)[number][];
  readonly canDiffer?: boolean;
  readonly folded?: boolean;
  readonly problem?: string | undefined;
  readonly children?: ReactNode;
};

export function PolicyChoice({
  policy,
  onChange,
  offered = policies,
  canDiffer = false,
  folded = false,
  problem,
  children,
}: PolicyChoiceProps) {
  const [open, setOpen] = useState(!folded);
  return (
    <Section label="What it may do">
      <YStack>
        <Reveal open={!open}>
          <Chosen policy={policy} onPress={() => setOpen(true)} />
        </Reveal>
        <Reveal open={open} follows>
          <YStack role="radiogroup" aria-label="What it may do">
            <Reveal open={canDiffer}>
              <ChoiceRow
                kind="radio"
                label={differs.title}
                explanation={differs.explanation}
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
