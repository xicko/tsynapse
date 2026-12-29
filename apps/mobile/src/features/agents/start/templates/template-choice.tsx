import { t } from '@lingui/core/macro';
import { Trash2 } from '@tamagui/lucide-icons';
import { FieldNote, IconButton, Reveal } from '@tsynapse/ui';
import { SelectField } from '@tsynapse/ui/fields/select-field';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import type { Choices } from '../choices';
import type { StartOption } from '../start-options';

import { leftOut } from './template-parts';
import type { useTemplate } from './use-template';

type TemplateChoiceProps = {
  readonly template: ReturnType<typeof useTemplate>;
  readonly options: readonly StartOption[];
  readonly wanted: Choices;
  readonly possible: Choices;
};

function missingNote(names: readonly string[]): string | undefined {
  if (names.length === 0) return undefined;
  return t`Left out, because its agent cannot start there now: ${{ names: names.join(', ') }}`;
}

export function TemplateChoice({ template, options, wanted, possible }: TemplateChoiceProps) {
  const { items, chosen, use, remove } = template;
  const nameOf = (id: string) =>
    options.find(({ node }) => node.id === id)?.node.displayName ??
    t`a computer that is no longer in the list`;
  const names = new Set(
    leftOut(chosen, wanted, possible).map(({ nodeId }) => revealHidden(nameOf(nodeId))),
  );
  return (
    <Reveal open={items.length > 0} follows>
      <YStack gap="$2" pb="$4">
        <XStack items="flex-end" gap="$2">
          <View flex={1} minW={0}>
            <SelectField
              label={t`Template`}
              nothing={t`Choose one`}
              value={chosen?.id}
              offers={items.map(({ id, name }) => ({ value: id, label: revealHidden(name) }))}
              onChange={use}
            />
          </View>
          {chosen ? (
            <IconButton
              label={t`Delete ${{ name: revealHidden(chosen.name) }}`}
              icon={Trash2}
              look="secondary"
              onPress={remove}
            />
          ) : null}
        </XStack>
        <FieldNote hint={missingNote([...names])} />
      </YStack>
    </Reveal>
  );
}
