import { ClipboardPaste } from '@tamagui/lucide-icons';
import { Button, useTypedText } from '@tsynapse/ui';
import { ClipboardPasteButton, isPasteButtonAvailable } from 'expo-clipboard';
import { useState } from 'react';
import { Input, XGroup, YStack } from 'tamagui';

import { useGrowingField } from '@/components/use-growing-field';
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
  useTypedText(text);
  const { share, isPending } = useShareText();
  const growing = useGrowingField(text, tallest);

  const send = async () => {
    if (await share(text)) setText('');
  };

  return (
    <YStack gap="$2" items="flex-start">
      <XGroup width="100%">
        <Input
          flex={1}
          multiline
          height="auto"
          minH={44}
          py="$3"
          borderWidth={1}
          borderColor="$borderColor"
          placeholder="Type or paste a text for your devices"
          aria-label="Text for your devices"
          autoComplete="off"
          value={text}
          onChangeText={setText}
          {...growing}
        />
        <Button
          height="auto"
          minH={44}
          borderWidth={1}
          borderLeftWidth={0}
          borderColor="$borderColor"
          busy={isPending}
          disabled={!text.trim()}
          onPress={() => void send()}
        >
          Send
        </Button>
      </XGroup>
      <SendCopied busy={isPending} onText={(copied) => void share(copied)} />
    </YStack>
  );
}
