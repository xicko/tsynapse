import type { X } from '@tamagui/lucide-icons';
import { QuietButton, showMenu } from '@tsynapse/ui';

type Offer<Value> = { readonly value: Value; readonly label: string };

type ValueButtonProps<Value> = {
  readonly label: string;
  readonly icon: typeof X;
  readonly value: Value;
  readonly offers: readonly Offer<Value>[];
  readonly shown?: string;
  readonly disabled?: boolean;
  readonly onChange: (value: Value) => void;
};

export function ValueButton<Value extends string | number>({
  label,
  icon,
  value,
  offers,
  shown = offers.find((offer) => offer.value === value)?.label ?? label,
  disabled = false,
  onChange,
}: ValueButtonProps<Value>) {
  const items = offers.map((offer) => ({
    name: String(offer.value),
    label: offer.label,
    chosen: offer.value === value,
    run: () => onChange(offer.value),
  }));
  return (
    <QuietButton
      icon={icon}
      tone="full"
      aria-label={`${label}: ${shown}`}
      disabled={disabled}
      onPress={(pressed) => showMenu(label, items, pressed)}
    >
      {shown}
    </QuietButton>
  );
}
