import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';

export function ConnectedElsewhere() {
  return (
    <Text fontSize="$2" color="$textMuted">
      {t`The install command set up tsynapse here. Run it again with --capabilities to change what it does.`}
    </Text>
  );
}
