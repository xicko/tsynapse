import { plural, t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';

import { useChooseLoadLimit, useLoadLimits } from '@/features/agents/load/limit-queries';
import { limitShown } from '@/features/agents/load/limit-words';
import { policies } from '@/features/agents/names';
import { isForAgents } from '@/features/nodes/capabilities';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

import { settingsFor } from './setting-plan';
import { TakeOver } from './take-over';

type SettingOffersProps = { readonly node: Node; readonly source: string };

export function SettingOffers({ node, source }: SettingOffersProps) {
  const { data: limits } = useLoadLimits();
  const { settings } = useSettings();
  const { choose, wanted } = useChooseLoadLimit(node.id);
  const { mutate, isPending } = useChangeSettings();
  const { limit, policy } = settingsFor(
    source,
    node.id,
    limits?.items,
    settings?.agentPolicyExceptions,
  );
  const title = policies.find(({ value }) => value === policy)?.title;
  const rows = [
    ...(limit === undefined
      ? []
      : [{ key: 'limit', label: t`Limit for agents`, explanation: limitShown(limit) }]),
    ...(title === undefined
      ? []
      : [{ key: 'policy', label: t`New agent sessions here`, explanation: title }]),
  ];
  return (
    <TakeOver
      label={t`Settings`}
      rows={isForAgents(node) ? rows : []}
      take={(count) =>
        plural(count, {
          0: 'Nothing is chosen',
          one: 'Take over # setting',
          other: 'Take over # settings',
        })
      }
      busy={wanted !== undefined || isPending}
      onTake={(keys) => {
        if (keys.includes('limit') && limit !== undefined) choose({ percent: limit });
        if (keys.includes('policy') && policy !== undefined) {
          mutate({ agentPolicyExceptions: { [node.id]: policy } });
        }
      }}
    />
  );
}
