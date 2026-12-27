import { t } from '@lingui/core/macro';
import type { AgentProvider } from '@tsynapse/api';
import { ChoiceGroup, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { namedModels } from '../running-model';

type ModelChoiceProps = {
  readonly models: NonNullable<AgentProvider['models']>;
  readonly model: string;
  readonly onChange: (model: string) => void;
  readonly canBeDefault?: boolean;
};

const standard = { value: '', label: t`Default` };

export function ModelChoice({ models, model, onChange, canBeDefault = true }: ModelChoiceProps) {
  const named = namedModels(models).map(({ id, name }) => ({ value: id, label: name }));
  const known = canBeDefault ? [standard, ...named] : named;
  const [typed, setTyped] = useState(known.some(({ value }) => value === model) ? '' : model);
  const hasChoices = models.length > 0;
  const choose = (chosen: string) => {
    setTyped('');
    onChange(chosen);
  };
  const type = (name: string) => {
    setTyped(name);
    onChange(name);
  };
  return (
    <YStack gap="$3">
      {hasChoices ? (
        <ChoiceGroup label={t`Model`} choices={known} selected={model} onSelect={choose} />
      ) : null}
      <TextField
        label={hasChoices ? t`Another model` : t`Model`}
        placeholder={hasChoices ? t`Its exact name` : t`The default of the agent`}
        value={typed}
        onChangeText={type}
        autoCapitalize="none"
        autoCorrect={false}
        autoComplete="off"
        maxLength={100}
      />
    </YStack>
  );
}
