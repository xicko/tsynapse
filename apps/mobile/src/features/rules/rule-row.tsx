import type { Rule } from '@tsynapse/api';
import {
  Bell,
  Bot,
  CircleCheck,
  CircleX,
  House,
  LogOut,
  Nfc,
  Power,
  PowerOff,
  TriangleAlert,
  Workflow,
} from '@tamagui/lucide-icons';
import { Row } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { RuleSwitch } from './rule-switch';
import {
  asName,
  isFailing,
  lastRunWords,
  sentenceOf,
  whatIsGone,
  type TriggerKind,
} from './rule-words';
import { openRule, useRuleMenu } from './use-rule-menu';

const icons: Readonly<Record<string, typeof House>> = {
  home: House,
  away: LogOut,
  'device-on': Power,
  'device-off': PowerOff,
  message: Bell,
  problem: TriangleAlert,
  'job-done': CircleCheck,
  'job-failed': CircleX,
  'agent-done': Bot,
  tag: Nfc,
} satisfies Record<TriggerKind, typeof House>;

type RuleRowProps = {
  readonly rule: Rule;
  readonly now: number;
  readonly shown?: boolean | undefined;
};

export function RuleRow({ rule, now, shown }: RuleRowProps) {
  const sentence = sentenceOf(rule);
  const isNamedAfterIt = rule.name === asName(sentence);
  return (
    <XStack items="center" bg={shown ? '$accentSurface' : '$surface'}>
      <View flex={1} minW={0}>
        <Row
          title={rule.name}
          titleLines={5}
          icon={icons[rule.trigger.kind] ?? Workflow}
          detail={[isNamedAfterIt ? undefined : sentence, lastRunWords(rule, now)]
            .filter(Boolean)
            .join(' · ')}
          detailLines={5}
          problem={whatIsGone(rule) ?? (isFailing(rule) ? rule.lastRun?.message : undefined)}
          trailing={null}
          shown={shown}
          actions={useRuleMenu(rule, shown)}
          onPress={() => openRule(rule)}
        />
      </View>
      <View paddingInlineEnd="$4">
        <RuleSwitch rule={rule} />
      </View>
    </XStack>
  );
}
