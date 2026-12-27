import { Text } from '@tsynapse/ui';

type ConnectedElsewhereProps = { readonly appReadsNotifications: boolean };

export function ConnectedElsewhere({ appReadsNotifications }: ConnectedElsewhereProps) {
  const hidden = appReadsNotifications
    ? 'files, the shell and agents'
    : 'files, the shell, agents and notifications';
  return (
    <Text fontSize="$2" color="$textMuted">
      {`The install command set up tsynapse here, so the switches for ${hidden} are not shown. Run it again with --capabilities to change them.`}
    </Text>
  );
}
