import { Reveal, SheetButton, SheetButtons, SteadyCaption } from '@tsynapse/ui';
import { ArrowLeft, type Check } from '@tamagui/lucide-icons';
import { Text, YStack } from 'tamagui';

type FormButtonsProps = {
  readonly submitLabel: string;
  readonly busyLabel: string;
  readonly icon: typeof Check;
  readonly busy: boolean;
  readonly disabled?: boolean;
  readonly problem?: string | undefined;
  readonly onCancel: () => void;
  readonly onSubmit: () => void;
};

export function FormButtons({
  submitLabel,
  busyLabel,
  icon,
  busy,
  disabled = false,
  problem,
  onCancel,
  onSubmit,
}: FormButtonsProps) {
  return (
    <YStack gap="$3">
      <Reveal open={problem !== undefined} inGap="$3">
        <Text role="alert" fontSize="$2" color="$dangerText">
          {problem}
        </Text>
      </Reveal>
      <SheetButtons>
        <SheetButton icon={ArrowLeft} onPress={onCancel}>
          Cancel
        </SheetButton>
        <SheetButton look="primary" icon={icon} busy={busy} disabled={disabled} onPress={onSubmit}>
          <SteadyCaption shown={busy ? busyLabel : submitLabel} others={[submitLabel, busyLabel]} />
        </SheetButton>
      </SheetButtons>
    </YStack>
  );
}
