import { t } from '@lingui/core/macro';
import { ChoiceGroup, Reveal } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { effortName } from '../efforts';

type EffortChoiceProps = {
  readonly efforts: readonly string[];
  readonly effort: string;
  readonly onChange: (effort: string) => void;
  readonly inGap: ComponentProps<typeof Reveal>['inGap'];
  readonly canBeDefault?: boolean;
};

const standard = { value: '', label: t`Default` };

export function EffortChoice({
  efforts,
  effort,
  onChange,
  inGap,
  canBeDefault = true,
}: EffortChoiceProps) {
  const named = efforts.map((value) => ({ value, label: effortName(value) }));
  return (
    <Reveal open={efforts.length > 0} inGap={inGap}>
      <ChoiceGroup
        label={t`Effort`}
        choices={canBeDefault ? [standard, ...named] : named}
        selected={effort}
        onSelect={onChange}
        hint={effort ? undefined : t`The agent uses its default until you choose one.`}
      />
    </Reveal>
  );
}
