import type { Rule } from '@tsynapse/api';
import { Switch } from '@tsynapse/ui/choices/switch';

import { useRuleSwitch } from './rules-queries';

export function RuleSwitch({ rule }: { readonly rule: Rule }) {
  const { enabled, saving, toggle } = useRuleSwitch(rule);
  return <Switch label={`${rule.name} enabled`} value={enabled} busy={saving} onChange={toggle} />;
}
