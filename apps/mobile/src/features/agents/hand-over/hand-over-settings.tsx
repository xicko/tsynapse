import type { AgentHandOverRule } from '@tsynapse/api';
import { Group, Reveal, Row, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { providerName } from '../names';

import { useChangeRule, usePossibleRules } from './hand-over-queries';
import { openHandOver } from './open-hand-over';
import { readsWords, ruleWords } from './hand-over-words';

function Rule({ rule }: { readonly rule: AgentHandOverRule }) {
  const { mutate, isPending, variables } = useChangeRule(rule.provider);
  const enabled = isPending ? variables.enabled : rule.enabled;
  const { provider: _, ...body } = rule;
  const target = providerName(rule.target);
  return (
    <Group>
      <SwitchRow
        label={`If ${providerName(rule.provider)} reaches its limit, go on with ${target}`}
        hint={`${readsWords(rule.target)} It works in the same folder, at most 3 times a day for one task`}
        value={enabled}
        saving={isPending}
        onChange={(wanted) =>
          mutate(
            { ...body, enabled: wanted },
            { onError: (error) => showFailure('Not saved', error) },
          )
        }
      />
      <Reveal open={enabled}>
        <Row
          title={`How ${target} works`}
          detail={ruleWords(rule)}
          onPress={() => openHandOver({ ...rule, enabled })}
        />
      </Reveal>
    </Group>
  );
}

export function HandOverSettings({ goesOn }: { readonly goesOn: boolean }) {
  const rules = usePossibleRules();
  return (
    <Reveal open={goesOn && rules.length > 0} inGap="$5">
      <YStack gap="$3">
        {rules.map((rule) => (
          <Rule key={rule.provider} rule={rule} />
        ))}
      </YStack>
    </Reveal>
  );
}
