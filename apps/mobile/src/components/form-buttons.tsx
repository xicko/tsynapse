import { ArrowLeft, type Check } from '@tamagui/lucide-icons';
import { Button, Spinner, Text, XStack, YStack } from 'tamagui';

const half = { grow: 1, shrink: 1, flexBasis: 0 } as const;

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
        <Text role="alert" fontSize="$2" color="$red9">
          {problem}
        </Text>
      ) : null}
      <XStack gap="$3">
        <Button {...half} icon={ArrowLeft} onPress={onCancel}>
          Cancel
        </Button>
        <Button
          {...half}
          themeInverse
          icon={busy ? <Spinner size="small" color="$color" /> : icon}
          disabled={busy}
          aria-disabled={busy}
          aria-busy={busy}
          onPress={onSubmit}
        >
          {busy ? busyLabel : submitLabel}
        </Button>
      </XStack>
    </YStack>
  );
}
