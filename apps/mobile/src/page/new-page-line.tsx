import { t } from '@lingui/core/macro';
import { Button, Reveal, Spoken, Text } from '@tsynapse/ui';

import { loadPage } from './load-page';
import { useNewPageStore } from './new-page-store';

export function NewPageLine() {
  const isOffered = useNewPageStore((state) => state.isOffered);
  return (
    <Reveal open={isOffered}>
      <Spoken
        role="status"
        flexDirection="row"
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
          {t`The hub was updated. Load the page again when you are done here.`}
        </Text>
        <Button size="$3" minH="$true" onPress={() => loadPage()}>
          {t`Load again`}
        </Button>
      </Spoken>
    </Reveal>
  );
}
