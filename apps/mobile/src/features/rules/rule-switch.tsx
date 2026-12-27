import { t } from '@lingui/core/macro';
import type { Rule } from '@tsynapse/api';
import { Switch } from '@tsynapse/ui/choices/switch';

import { useRuleSwitch } from './rules-queries';

export function RuleSwitch({ rule }: { readonly rule: Rule }) {
  const { name } = rule;
  const { enabled, saving, toggle } = useRuleSwitch(rule);
  return <Switch label={t`${name} enabled`} value={enabled} busy={saving} onChange={toggle} />;
}
