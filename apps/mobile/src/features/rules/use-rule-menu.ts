import { t } from '@lingui/core/macro';
import type { Rule } from '@tsynapse/api';
import { History, Pause, Pencil, Play, Trash2 } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { router } from 'expo-router';

import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';

import { useDeleteRule, useRuleSwitch } from './rules-queries';

export function openRule({ id }: Pick<Rule, 'id'>): void {
  if (hasDetails()) openOnTab({ pathname: '/crons', params: { tab: 'rules', rule: id } });
  else router.push({ pathname: '/rules/[ruleId]', params: { ruleId: id } });
}

export const editRule = (rule: Rule) => void openSheet('rule-sheet', { rule });

export function useRuleMenu(rule: Rule, shown = false): readonly MenuItem[] {
  const { enabled, toggle } = useRuleSwitch(rule);
  const remove = useDeleteRule(rule);
  return [
    { name: 'open', label: t`History`, icon: History, run: () => openRule(rule) },
    { name: 'edit', label: t`Edit`, icon: Pencil, run: () => editRule(rule) },
    {
      name: 'switch',
      label: enabled ? t`Pause` : t`Turn on`,
      icon: enabled ? Pause : Play,
      run: toggle,
    },
    {
      name: 'delete',
      label: t`Delete`,
      icon: Trash2,
      danger: true,
      run: () => {
        const goOn = shown ? leaveShown() : undefined;
        remove();
        goOn?.();
      },
    },
  ];
}
