import { Button, Text, View } from 'tamagui';

type SwitchRowProps = {
  readonly label: string;
  readonly value: boolean;
  readonly saving: boolean;
  readonly onChange: (value: boolean) => void;
};

function Track({ on }: { readonly on: boolean }) {
  return (
    <View
      width={44}
      height={24}
      rounded={12}
      p={2}
      justify="center"
      items={on ? 'flex-end' : 'flex-start'}
      bg={on ? '$color12' : '$color4'}
      borderWidth={1}
      borderColor="$color8"
    >
      <View width={18} height={18} rounded={9} bg={on ? '$color1' : '$color8'} />
    </View>
  );
}

export function SwitchRow({ label, value, saving, onChange }: SwitchRowProps) {
  return (
    <Button
      chromeless
      role="switch"
      aria-label={label}
      aria-checked={value}
      aria-busy={saving}
      height="auto"
      minH={44}
      px="$2"
      justify="space-between"
      opacity={saving ? 0.7 : 1}
      onPress={() => onChange(!value)}
    >
      <Text flex={1} text="left">
        {label}
      </Text>
      <Track on={value} />
    </Button>
  );
}
