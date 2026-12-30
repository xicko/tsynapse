import { t } from '@lingui/core/macro';
import { Smartphone } from '@tamagui/lucide-icons';

import { AnswerButton } from '@/components/answer-button';

type AskPhoneButtonProps = {
  readonly wasSent: boolean;
  readonly busy: boolean;
  readonly disabled: boolean;
  readonly short?: boolean;
  readonly onPress: () => void;
};

export function AskPhoneButton({
  wasSent,
  busy,
  disabled,
  short = false,
  onPress,
}: AskPhoneButtonProps) {
  return (
    <AnswerButton
      key="ask the phone"
      look="primary"
      {...(short ? {} : { icon: Smartphone })}
      disabled={disabled}
      busy={busy}
      onPress={onPress}
    >
      {wasSent ? t`Send again` : t`Ask the phone`}
    </AnswerButton>
  );
}
