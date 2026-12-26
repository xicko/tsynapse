import { ClipboardPaste } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { ClipboardPasteButton, isPasteButtonAvailable } from 'expo-clipboard';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { canReadClipboard, readClipboard } from '@/features/terminals/pane/clipboard';

import { useShareText } from './use-share-text';

const tallest = 160;
const pasteButton = { width: 120, height: 44 };

type SendCopiedProps = {
  readonly busy: boolean;
  readonly onText: (text: string) => void;
};

function SendCopied({ busy, onText }: SendCopiedProps) {
  if (isPasteButtonAvailable) {
    return (
      <ClipboardPasteButton
        style={pasteButton}
        cornerStyle="medium"
        acceptedContentTypes={['plain-text']}
        onPress={(pasted) => {
          if (pasted.type === 'text') onText(pasted.text);
        }}
      />
    );
  }
  if (!canReadClipboard()) return null;
  const read = async () => {
    const text = await readClipboard();
    if (text) onText(text);
  };
  return (
    <Button look="outline" icon={ClipboardPaste} busy={busy} onPress={() => void read()}>
      Send what I copied here
    </Button>
  );
}

export function ClipComposer() {
  const [text, setText] = useState('');
  const { share, isPending } = useShareText();

  const send = async () => {
    if (await share(text)) setText('');
  };

  return (
    <YStack gap="$2">
      <FieldWithEnd
        label="Text for your devices"
        labelShown={false}
        placeholder="Type or paste a text for your devices"
        autoComplete="off"
        value={text}
        onChangeText={setText}
        tallest={tallest}
        onSubmit={() => void send()}
        end={
          <Button busy={isPending} disabled={!text.trim()} onPress={() => void send()}>
            Send
          </Button>
        }
      />
      <XStack>
        <SendCopied busy={isPending} onText={(copied) => void share(copied)} />
      </XStack>
    </YStack>
  );
}
