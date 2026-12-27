import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';

type ConnectedElsewhereProps = { readonly appReadsNotifications: boolean };

export function ConnectedElsewhere({ appReadsNotifications }: ConnectedElsewhereProps) {
  const hidden = appReadsNotifications
    ? t`The install command set up tsynapse here, so the switches for files, the shell and agents are not shown.`
    : t`The install command set up tsynapse here, so the switches for files, the shell, agents and notifications are not shown.`;
  return (
    <Text fontSize="$2" color="$textMuted">
      {[hidden, t`Run it again with --capabilities to change them.`].join(' ')}
    </Text>
  );
}
