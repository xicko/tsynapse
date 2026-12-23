import { SheetButton, SheetButtons } from '@tsynapse/ui';
import { ArrowLeft, type Check } from '@tamagui/lucide-icons';
import { Text, YStack } from 'tamagui';

type FormButtonsProps = {
  readonly submitLabel: string;
  readonly busyLabel: string;
  readonly icon: typeof Check;
  readonly busy: boolean;
  readonly problem?: string | undefined;
  readonly onCancel: () => void;
  readonly onSubmit: () => void;
};

export function FormButtons({
  submitLabel,
  busyLabel,
  icon,
  busy,
  problem,
  onCancel,
  onSubmit,
}: FormButtonsProps) {
  return (
    <YStack gap="$3">
      {problem ? (
        <Text role="alert" fontSize="$2" color="$dangerText">
          {problem}
        </Text>
      ) : null}
      <SheetButtons>
        <SheetButton icon={ArrowLeft} onPress={onCancel}>
          Cancel
        </SheetButton>
        <SheetButton look="primary" icon={icon} busy={busy} onPress={onSubmit}>
          {busy ? busyLabel : submitLabel}
        </SheetButton>
      </SheetButtons>
    </YStack>
  );
}
