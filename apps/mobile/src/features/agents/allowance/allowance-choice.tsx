import { t } from '@lingui/core/macro';
import { ChoiceGroup, Reveal, Section, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { useState } from 'react';
import { YStack } from 'tamagui';

import {
  allowanceInShort,
  minuteChoices,
  tokenChoices,
  type AllowanceChoice as Allowance,
} from './allowance-words';

type AllowanceChoiceProps = {
  readonly allowance: Allowance;
  readonly before: Allowance;
  readonly onChange: (allowance: Allowance) => void;
};

export function AllowanceChoice({ allowance, before, onChange }: AllowanceChoiceProps) {
  const [open, setOpen] = useState(false);
  const words = allowanceInShort(allowance);
  return (
    <Section label={t`Allowance`}>
      <YStack>
        <Reveal open={!open}>
          <FoldHead
            open={false}
            name={t`Allowance: ${words}. Choose another`}
            onToggle={() => setOpen(true)}
          >
            <Text fontSize="$4">{words}</Text>
          </FoldHead>
        </Reveal>
        <Reveal open={open} follows>
          <YStack gap="$4">
            <ChoiceGroup
              label={t`Tokens`}
              choices={tokenChoices(before.tokens)}
              selected={allowance.tokens}
              onSelect={(tokens) => onChange({ ...allowance, tokens })}
            />
            <ChoiceGroup
              label={t`Working time`}
              choices={minuteChoices(before.minutes)}
              selected={allowance.minutes}
              onSelect={(minutes) => onChange({ ...allowance, minutes })}
            />
            <Text fontSize="$2" color="$textMuted">
              {t`Counts from now on. When it is used up, the agent stops until you send a message.`}
            </Text>
          </YStack>
        </Reveal>
      </YStack>
    </Section>
  );
}
