import { Check, Minus, X } from '@tamagui/lucide-icons';
import { Button, Spinner, View } from 'tamagui';

type SwitchRowProps = {
  readonly label: string;
  readonly value: boolean | undefined;
  readonly saving: boolean;
  readonly onChange: (value: boolean) => void;
};

function SavingIcon() {
  return (
    <View width={16} height={16} items="center" justify="center">
      <Spinner size="small" color="$color" />
    </View>
  );
}

export function SwitchRow({ label, value, saving, onChange }: SwitchRowProps) {
  const known = value !== undefined;
  const icon = known ? (value ? Check : X) : Minus;
  return (
    <Button
      justify="flex-start"
      role="switch"
      aria-label={label}
      aria-checked={value ?? false}
      aria-disabled={!known}
      aria-busy={saving}
      disabled={!known}
      icon={saving ? SavingIcon : icon}
      onPress={() => onChange(!value)}
    >
      {known ? (value ? 'Enabled' : 'Disabled') : 'No data'}
    </Button>
  );
}
