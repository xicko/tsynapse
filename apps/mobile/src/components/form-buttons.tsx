import { Problem, Reveal, SheetButton, SheetButtons } from '@tsynapse/ui';
import { SheetFooter } from '@tsynapse/ui/sheets';
import { ArrowLeft, type Check } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

type FormButtonsProps = {
  readonly submitLabel: string;
  readonly icon: typeof Check;
  readonly busy: boolean;
  readonly disabled?: boolean;
  readonly problem?: string | undefined;
  readonly onCancel: () => void;
  readonly onSubmit: () => void;
};

export function FormButtons({
  submitLabel,
  icon,
  busy,
  disabled = false,
  problem,
  onCancel,
  onSubmit,
}: FormButtonsProps) {
  return (
    <SheetFooter>
      <YStack gap="$3">
        <Reveal open={problem !== undefined} inGap="$3">
          <Problem>{problem}</Problem>
        </Reveal>
        <SheetButtons>
          <SheetButton icon={ArrowLeft} onPress={onCancel}>
            Cancel
          </SheetButton>
          <SheetButton
            look="primary"
            icon={icon}
            busy={busy}
            disabled={disabled}
            onPress={onSubmit}
          >
            {submitLabel}
          </SheetButton>
        </SheetButtons>
      </YStack>
    </SheetFooter>
  );
}
