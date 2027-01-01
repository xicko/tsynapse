import { YStack } from 'tamagui';

import { DeleteButton } from '@/components/delete-button';
import { StopButton } from '@/components/stop-button';

import type { SomeExamples } from '../../catalog';
import { nothingHappens, type ShownProps } from '../../example';

const DeleteButtons = ({ data }: ShownProps) => (
  <YStack gap="$2" items="flex-start">
    <DeleteButton onPress={nothingHappens} />
    <DeleteButton onPress={nothingHappens}>{data.labels[0] ?? ''}</DeleteButton>
    <DeleteButton wide self="stretch" onPress={nothingHappens} />
  </YStack>
);

const saidBeside = 'what failed is said beside the button';

export const ending = {
  DeleteButton: {
    Shown: DeleteButtons,
    states: {
      disabled: () => <DeleteButton disabled />,
      busy: () => <DeleteButton busy />,
      error: saidBeside,
      empty: 'without words of its own it says Delete',
    },
  },
  StopButton: {
    Shown: () => <StopButton self="flex-start" label="Stop the build" onPress={nothingHappens} />,
    states: {
      disabled: 'its page leaves it out when nothing runs',
      busy: () => <StopButton busy self="flex-start" label="Stop the slow build" />,
      error: saidBeside,
      empty: 'it always says Stop',
    },
  },
} satisfies SomeExamples<'buttons'>;
