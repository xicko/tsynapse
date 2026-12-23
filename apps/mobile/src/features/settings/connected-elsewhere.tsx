import { Text } from 'tamagui';

const text =
  'What this computer may do is set there, so the switches for files, the shell, agents and notifications are not shown here. To change it, run the install command again with --capabilities. To use this app instead, run tsyn uninstall.';

export function ConnectedElsewhere() {
  return (
    <Text fontSize="$2" color="$textMuted">
      {text}
    </Text>
  );
}
