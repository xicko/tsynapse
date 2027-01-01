import { t } from '@lingui/core/macro';
import { Card, QuietButton, Section, Text } from '@tsynapse/ui';
import { QuietActions } from '@tsynapse/ui/content/quiet-actions';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { ListChecks, ListX } from '@tamagui/lucide-icons';
import { useState } from 'react';

import { revealHidden } from '@/components/plain-text';

import { managerName } from '../programs-words';
import { keyOf, type Offer } from './set-up-plan';
import { explanationOf, restOf } from './set-up-words';

const shownAtFirst = 60;

type OfferListProps = {
  readonly offer: Offer;
  readonly skipped: ReadonlySet<string>;
  readonly onSkip: (keys: readonly string[], skip: boolean) => void;
};

export function OfferList({ offer, skipped, onSkip }: OfferListProps) {
  const [all, setAll] = useState(false);
  const { manager, missing } = offer;
  const rest = restOf(offer);
  const keys = missing.map((entry) => keyOf(manager, entry));
  const chosen = keys.filter((key) => !skipped.has(key)).length;
  const shown = all ? missing : missing.slice(0, shownAtFirst);
  return (
    <Section
      label={t`${{ managerName: managerName(manager) }} · ${chosen} of ${{ count: missing.length }}`}
    >
      {rest ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {rest}
        </Text>
      ) : null}
      {missing.length > 0 ? (
        <Card p="$2" gap="$0">
          {shown.map((entry) => {
            const key = keyOf(manager, entry);
            const explanation = explanationOf(entry);
            return (
              <Checkbox
                key={key}
                label={revealHidden(entry.name)}
                explanation={explanation}
                value={!skipped.has(key)}
                onChange={(chooses) => onSkip([key], !chooses)}
              />
            );
          })}
        </Card>
      ) : null}
      {missing.length > 1 ? (
        <QuietActions more={t`More`}>
          <QuietButton
            icon={chosen > 0 ? ListX : ListChecks}
            onPress={() => onSkip(keys, chosen > 0)}
          >
            {chosen > 0 ? t`Choose none` : t`Choose all`}
          </QuietButton>
          {shown.length < missing.length ? (
            <ShowMore more={missing.length - shown.length} onPress={() => setAll(true)} />
          ) : null}
        </QuietActions>
      ) : null}
    </Section>
  );
}
