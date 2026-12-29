import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { ChoiceGroup, Reveal } from '@tsynapse/ui';
import { View } from 'tamagui';

import { StepGuardRow } from '@/features/agents/dangers/step-guard-row';
import { policies, warningOf } from '@/features/agents/names';
import { isForAgents } from '@/features/nodes/capabilities';
import { useNode } from '@/features/nodes/nodes-queries';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { isComputer } from './device-facts';

const choices = [
  { value: 'default', label: t`Like all others` },
  ...policies.map(({ value, title }) => ({ value, label: title })),
] as const;

export function NewSessionsChoice({ device }: { readonly device: Device }) {
  const { query, settings, unsaved, waits } = useSettings();
  useTellMissing(query, t`the settings`, isComputer(device));
  const { mutate } = useChangeSettings();
  const node = useNode(device.id);
  const exceptions = settings?.agentPolicyExceptions;
  const own = exceptions?.[device.id];
  const isUnsaved = unsaved.agentPolicyExceptions?.[device.id] !== undefined;
  const isOffered = exceptions !== undefined && node !== undefined && isForAgents(node);
  return (
    <>
      <Reveal open={isOffered || own !== undefined} inGap="$4">
        <View py="$2">
          <ChoiceGroup
            label={t`New agent sessions here`}
            choices={choices}
            selected={own ?? 'default'}
            hint={isUnsaved && waits ? t`Waits for the hub` : warningOf(own)}
            onSelect={(chosen) => {
              if (chosen === (own ?? 'default')) return;
              mutate({ agentPolicyExceptions: { [device.id]: chosen } });
            }}
          />
        </View>
      </Reveal>
      {node ? <StepGuardRow node={node} /> : null}
    </>
  );
}
