import { t } from '@lingui/core/macro';
import { Smartphone } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

type AskPhoneButtonProps = {
  readonly wasSent: boolean;
  readonly busy: boolean;
  readonly disabled: boolean;
  readonly onPress: () => void;
};

export function AskPhoneButton({ wasSent, busy, disabled, onPress }: AskPhoneButtonProps) {
  return (
    <Button
      key="ask the phone"
      look="primary"
      px="$2"
      icon={Smartphone}
      disabled={disabled}
      busy={busy}
      onPress={onPress}
    >
      {wasSent ? t`Send again` : t`Ask the phone`}
    </Button>
  );
}
