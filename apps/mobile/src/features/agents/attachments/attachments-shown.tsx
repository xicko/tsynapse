import type { AgentAttachment } from '@tsynapse/api';
import { XStack } from 'tamagui';

import { useHubAddress } from '@/hub/use-hub-address';

import { attachmentAddress } from './attachment';
import { AttachmentTile } from './attachment-tile';

const side = 112;

type AttachmentsShownProps = { readonly attachments: readonly AgentAttachment[] | undefined };

export function AttachmentsShown({ attachments = [] }: AttachmentsShownProps) {
  const hubAddress = useHubAddress();
  if (attachments.length === 0) return null;
  return (
    <XStack flexWrap="wrap" gap="$2">
      {attachments.map((attachment) => (
        <AttachmentTile
          key={attachment.id}
          attachment={attachment}
          address={attachmentAddress(hubAddress, attachment.id)}
          side={side}
        />
      ))}
    </XStack>
  );
}
