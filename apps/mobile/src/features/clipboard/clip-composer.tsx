import { t } from '@lingui/core/macro';
import { ClipboardPaste } from '@tamagui/lucide-icons';
import { Button, FadeIn } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { ClipboardPasteButton, isPasteButtonAvailable } from 'expo-clipboard';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { QuietButton } from '@/components/quiet-button';
import { SendingLine, useIsSlow } from '@/components/sending-line';
import {
  canReadClipboard,
  readClipboard,
  readTextOrPicture,
} from '@/features/terminals/pane/clipboard';
import { pictureAt } from '@/features/terminals/pane/picture';

import { usePastedPicture } from './use-pasted-picture';
import { useSharePicture } from './use-share-picture';
import { useShareText } from './use-share-text';

const mostLines = 6;
const pasteButton = { width: 120, height: 44 };

type SendCopiedProps = {
  readonly busy: boolean;
  readonly withPictures: boolean;
  readonly onText: (text: string) => void;
  readonly onPicture: (address: string) => void;
};

function SendCopied({ busy, withPictures, onText, onPicture }: SendCopiedProps) {
  if (isPasteButtonAvailable) {
    return (
      <ClipboardPasteButton
        style={pasteButton}
        cornerStyle="medium"
        acceptedContentTypes={withPictures ? ['plain-text', 'image'] : ['plain-text']}
        onPress={(pasted) => {
          if (pasted.type === 'text') onText(pasted.text);
          else onPicture(pasted.data);
        }}
      />
    );
  }
  if (!canReadClipboard()) return null;
  const read = async () => {
    const found = withPictures ? await readTextOrPicture() : { text: await readClipboard() };
    if (!found) return;
    if ('picture' in found) onPicture(found.picture);
    else if (found.text) onText(found.text);
  };
  return (
    <Button
      look="outline"
      icon={ClipboardPaste}
      busy={busy}
      onPress={() => void read()}
    >{t`Send what I copied here`}</Button>
  );
}

export function ClipComposer({ withPictures }: { readonly withPictures: boolean }) {
  const [text, setText] = useState('');
  const { share, isPending } = useShareText();
  const { share: sharePicture, isPending: isSendingPicture } = useSharePicture();
  const isSlow = useIsSlow(isPending || isSendingPicture);
  usePastedPicture((picture) => void sharePicture(picture), withPictures);

  const send = async () => {
    if (await share(text)) setText('');
  };

  return (
    <YStack gap="$2">
      <FieldWithEnd
        label={t`Text for your devices`}
        labelShown={false}
        placeholder={t`Type or paste a text for your devices`}
        autoComplete="off"
        value={text}
        onChangeText={setText}
        mostLines={mostLines}
        onSubmit={() => void send()}
        end={
          <Button
            busy={isPending}
            disabled={!text.trim()}
            onPress={() => void send()}
          >{t`Send`}</Button>
        }
      />
      <XStack items="center" gap="$2">
        <SendCopied
          busy={isPending || isSendingPicture}
          withPictures={withPictures}
          onText={(copied) => void share(copied)}
          onPicture={(address) => void sharePicture(pictureAt(address))}
        />
        {isSlow ? (
          <FadeIn style={{ flexShrink: 1, minWidth: 0 }}>
            <SendingLine />
          </FadeIn>
        ) : null}
      </XStack>
    </YStack>
  );
}
