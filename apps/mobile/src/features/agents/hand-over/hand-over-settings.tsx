import { t } from '@lingui/core/macro';
import type { AgentHandOverRule } from '@tsynapse/api';
import { Group, Reveal, Row, SwitchRow } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { providerName } from '../names';

import { useChangeRule, usePossibleRules } from './hand-over-queries';
import { openHandOver } from './open-hand-over';
import { readsWords, ruleWords } from './hand-over-words';

function Rule({ rule }: { readonly rule: AgentHandOverRule }) {
  const { mutateAsync, isPending, variables } = useChangeRule(rule.provider);
  const enabled = isPending ? variables.enabled : rule.enabled;
  const { provider: _, ...body } = rule;
  const target = providerName(rule.target);
  const program = providerName(rule.provider);
  return (
    <Group>
      <SwitchRow
        label={t`${target} continues`}
        icon="handOver"
        hint={`${t`When ${program} reaches its limit.`} ${readsWords(rule.target)}`}
        value={enabled}
        saving={isPending}
        onChange={(wanted) =>
          void mutateAsync({ ...body, enabled: wanted }).catch((error: unknown) =>
            showFailure(t`Not saved`, error),
          )
        }
      />
      <Reveal open={enabled}>
        <Row
          title={t`How ${target} works`}
          icon="choices"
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
