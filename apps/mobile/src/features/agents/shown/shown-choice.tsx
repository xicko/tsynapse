import { Segments } from '@tsynapse/ui/choices/segments';
import { View } from 'tamagui';

import { useShownWorkStore, workChoices } from './shown-work';

export function ShownChoice() {
  const shown = useShownWorkStore((state) => state.shown);
  const show = useShownWorkStore((state) => state.show);
  return (
    <View pb="$3">
      <Segments
        label="What is shown of the work"
        choices={workChoices}
        selected={shown}
        onSelect={show}
      />
    </View>
  );
}
