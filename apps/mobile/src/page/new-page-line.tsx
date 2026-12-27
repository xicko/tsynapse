import { Button, Reveal } from '@tsynapse/ui';
import { Text, XStack } from 'tamagui';

import { loadPage } from './load-page';
import { useNewPageStore } from './new-page-store';

export function NewPageLine() {
  const isOld = useNewPageStore((state) => state.isOld);
  return (
    <Reveal open={isOld}>
      <XStack
        role="status"
        items="center"
        justify="center"
        flexWrap="wrap"
        gap="$3"
        mb="$2"
        px="$4"
        py="$1"
        bg="$warningSurface"
      >
        <Text shrink={1} fontSize="$2" fontWeight="600" color="$warningText">
          The hub was updated. Load the page again when you are done here.
        </Text>
        <Button size="$3" minH="$true" onPress={() => loadPage()}>
          Load again
        </Button>
      </XStack>
    </Reveal>
  );
}
