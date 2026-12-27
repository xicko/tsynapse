import { Segments } from '@tsynapse/ui/choices/segments';
import { View } from 'tamagui';

import { useShownWork, workChoices } from './shown-work';

export function ShownChoice() {
  const { shown, show } = useShownWork();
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
