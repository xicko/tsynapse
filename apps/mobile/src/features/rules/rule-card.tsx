import { plural, t } from '@lingui/core/macro';
import type { Rule } from '@tsynapse/api';
import { Card, Problem, Reveal, Text } from '@tsynapse/ui';
import { PenLine } from '@tamagui/lucide-icons';
import { View, XStack } from 'tamagui';

import { CardAction, CardActions, CardDelete } from '@/components/card-actions';
import { useHasDetails } from '@/navigation/layout-store';
import { failureMessage } from '@/hub/failure';

import { RuleSwitch } from './rule-switch';
import { TrialResult } from './rule-trial';
import { asName, sentenceOf, whatIsGone } from './rule-words';
import { useDeleteRule, useRuleTrial } from './rules-queries';
import { editRule } from './use-rule-menu';

type RuleCardProps = {
  readonly rule: Rule;
  readonly onDelete: () => () => void;
};

export function RuleCard({ rule, onDelete }: RuleCardProps) {
  const { name, mostPerHour } = rule;
  const isBeside = useHasDetails();
  const remove = useDeleteRule(rule);
  const trial = useRuleTrial(rule.id);
  const sentence = sentenceOf(rule);
  const gone = whatIsGone(rule);
  return (
    <Card>
      <XStack justify="space-between" items="center" gap="$3">
        <Text role="heading" flex={1} fontWeight="700" fontSize="$5" numberOfLines={4}>
          {name}
        </Text>
        <RuleSwitch rule={rule} />
      </XStack>
      {name === asName(sentence) ? null : <Text color="$textMuted">{sentence}</Text>}
      {gone ? <Problem>{gone}</Problem> : null}
      <Text fontSize="$2" color="$textMuted">
        {plural(mostPerHour, {
          1: 'At most once an hour',
          one: 'At most # time an hour',
          other: 'At most # times an hour',
        })}
      </Text>
      <Reveal open={trial.data !== undefined && !trial.isPending} inGap="$3">
        {trial.data ? <TrialResult trial={trial.data} /> : null}
      </Reveal>
      <Reveal open={trial.error !== null} inGap="$3">
        <Problem>{trial.error ? failureMessage(trial.error) : undefined}</Problem>
      </Reveal>
      <View mt="$2">
        <CardActions>
          <CardDelete
            aria-label={t`Delete ${name}`}
            onPress={() => {
              const goOn = onDelete();
              remove();
              goOn();
            }}
          />
          <CardAction
            look="outline"
            icon={PenLine}
            aria-label={t`Edit ${name}`}
            onPress={() => editRule(rule)}
          >
            {t`Edit`}
          </CardAction>
          <CardAction
            look={isBeside ? 'outline' : 'primary'}
            aria-label={t`Try ${name}`}
            busy={trial.isPending}
            onPress={() => trial.mutate()}
          >
            {t`Try`}
          </CardAction>
        </CardActions>
      </View>
    </Card>
  );
}
