import { t } from '@lingui/core/macro';
import type { Approvers } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';

type PhoneNoteProps = { readonly approvers: Approvers; readonly wasSent: boolean };

export function PhoneNote({ approvers, wasSent }: PhoneNoteProps) {
  const phones = approvers.items.map(({ name }) => name).join(', ');
  const said = () => {
    if (!phones) return approvers.refusal;
    return wasSent
      ? t`Sent. Open the message on ${phones}.`
      : t`Your phone has to approve this: ${phones}.`;
  };
  return (
    <Text fontSize="$2" color="$color" aria-live="polite">
      {said()}
    </Text>
  );
}
