import { Text } from 'tamagui';

type ConnectedElsewhereProps = { readonly appReadsNotifications: boolean };

const textFor = (hidden: string) =>
  `What this computer may do is set there, so the switches for ${hidden} are not shown here. To change it, run the install command again with --capabilities. To use this app instead, run tsyn uninstall.`;

export function ConnectedElsewhere({ appReadsNotifications }: ConnectedElsewhereProps) {
  return (
    <Text fontSize="$2" color="$textMuted">
      {textFor(
        appReadsNotifications
          ? 'files, the shell and agents'
          : 'files, the shell, agents and notifications',
      )}
    </Text>
  );
}
