import { Button } from '@tsynapse/ui';
import { Input, Text, XGroup, YStack } from 'tamagui';

import { useGrowingField } from '@/components/use-growing-field';

import { lengthOf, longestNote } from './note-text';
import { mostWaiting } from './waiting/waiting-store';

const tallest = 220;

type KeyPress = {
  readonly nativeEvent: {
    readonly key: string;
    readonly metaKey?: boolean;
    readonly ctrlKey?: boolean;
  };
  readonly preventDefault: () => void;
};

type NoteComposerProps = {
  readonly text: string;
  readonly full: boolean;
  readonly onChange: (text: string) => void;
  readonly onSend: (text: string) => void;
};

function problemOf(length: number, full: boolean): string | undefined {
  if (length > longestNote) {
    return `This note has ${length.toLocaleString()} characters. The limit is ${longestNote.toLocaleString()}.`;
  }
  return full ? `${mostWaiting} notes already wait for the hub.` : undefined;
}

export function NoteComposer({ text, full, onChange, onSend }: NoteComposerProps) {
  const growing = useGrowingField(text, tallest);
  const problem = problemOf(lengthOf(text), full);
  const blocked = problem !== undefined || !text.trim();

  const send = () => {
    if (!blocked) onSend(text);
  };

  const sendOnShortcut = (event: KeyPress) => {
    const { key, metaKey, ctrlKey } = event.nativeEvent;
    if (key !== 'Enter' || !(metaKey || ctrlKey)) return;
    event.preventDefault();
    send();
  };

  return (
    <YStack gap="$2">
      {problem ? (
        <Text role="alert" fontSize="$2" color="$dangerText">
          {problem}
        </Text>
      ) : null}
      <XGroup>
        <Input
          flex={1}
          multiline
          height="auto"
          minH={44}
          py="$3"
          borderWidth={1}
          borderColor={problem ? '$danger' : '$borderColor'}
          placeholder="Message…"
          aria-label="Message"
          aria-invalid={problem !== undefined}
          value={text}
          onChangeText={onChange}
          onKeyPress={sendOnShortcut}
          {...growing}
        />
        <Button
          height="auto"
          minH={44}
          borderWidth={1}
          borderLeftWidth={0}
          borderColor="$borderColor"
          disabled={blocked}
          onPress={send}
        >
          Send
        </Button>
      </XGroup>
    </YStack>
  );
}
