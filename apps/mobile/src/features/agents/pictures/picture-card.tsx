import { t } from '@lingui/core/macro';
import { FileImage } from '@tamagui/lucide-icons';
import type { AgentEvent } from '@tsynapse/api';
import { reachable, scale, Text } from '@tsynapse/ui';
import { useRef, useState, type ComponentRef } from 'react';
import { View as Frame } from 'react-native';
import { View, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { Picture } from '@/features/files/view/picture';
import { PictureViewer } from '@/features/files/view/picture-viewer';
import { useHubAddress } from '@/hub/use-hub-address';
import { clockTime } from '@/time/format-time';

import { SaveButton } from '../artifacts/save-button';
import { useSeenInChat } from '../artifacts/to-review';
import { attachmentAddress, isShown } from '../attachments/attachment';

const widest = scale.width.narrow;
const height = (widest * 9) / 16;

type PictureCardProps = { readonly event: AgentEvent; readonly now: number };

export function PictureCard({ event, now }: PictureCardProps) {
  const hubAddress = useHubAddress();
  const [open, setOpen] = useState(false);
  const [broken, setBroken] = useState(false);
  const { text = '', attachments: [content] = [], at } = event;
  const about = revealHidden(text);
  const isThere = content !== undefined && isShown(content.mediaType);
  const card = useRef<ComponentRef<typeof Frame>>(null);
  useSeenInChat(card, isThere && !broken ? content.id : undefined);
  const address = isThere ? attachmentAddress(hubAddress, content.id) : undefined;
  const from = isThere
    ? t`Picture from the agent`
    : t`Picture from the agent, no longer on the hub`;
  return (
    <Frame ref={card}>
      <YStack gap="$2" maxW={widest}>
        {address ? (
          <View
            {...reachable}
            role="button"
            aria-label={
              broken ? t`Get the picture again: ${about}` : t`Look at the picture: ${about}`
            }
            height={height}
            rounded="$4"
            borderWidth="$line.hairline"
            borderColor="$borderColor"
            bg="$field"
            overflow="hidden"
            items="center"
            justify="center"
            gap="$2"
            cursor="pointer"
            onPress={() => (broken ? setBroken(false) : setOpen(true))}
          >
            <FileImage size="$icon.large" color="$textMuted" />
            {broken ? (
              <Text fontSize="$2" color="$textMuted">
                {t`Could not get the picture. Press to try again.`}
              </Text>
            ) : (
              <Picture address={address} label="" fit="contain" onFailed={() => setBroken(true)} />
            )}
          </View>
        ) : null}
        <YStack gap="$1">
          <Text fontSize="$3">{about}</Text>
          <Text fontSize="$1" color="$textMuted">
            {`${from} · ${clockTime(at, now)}`}
          </Text>
        </YStack>
        {open && address && content ? (
          <PictureViewer address={address} name={about} onClose={() => setOpen(false)}>
            <SaveButton look="secondary" contentId={content.id} onLeave={() => setOpen(false)} />
          </PictureViewer>
        ) : null}
      </YStack>
    </Frame>
  );
}
