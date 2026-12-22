import { useState } from 'react';
import { Platform } from 'react-native';
import { Button, Input, Spinner, Text, XGroup, YStack } from 'tamagui';

import { failureMessage, fieldErrors } from '@/hub/failure';

import { lengthOf, longestNote, unsentPart } from './note-text';
import { useSendNote } from './notes-queries';

const tallest = 220;
const growing = Platform.OS === 'web' ? { style: { fieldSizing: 'content' } as object } : {};

type KeyPress = {
  readonly nativeEvent: {
    readonly key: string;
    readonly metaKey?: boolean;
    readonly ctrlKey?: boolean;
  };
  readonly preventDefault: () => void;
};

export function NoteComposer({ onSent }: { readonly onSent: () => void }) {
  const [text, setText] = useState('');
  const { mutate, isPending, error, reset } = useSendNote();
  const tooLong = lengthOf(text) > longestNote;
  const refusal = error ? (fieldErrors(error)['body'] ?? failureMessage(error)) : undefined;
  const problem = tooLong
    ? `This note has ${lengthOf(text).toLocaleString()} characters. The limit is ${longestNote.toLocaleString()}.`
    : refusal;
  const blocked = isPending || tooLong || !text.trim();

  const send = () => {
    if (blocked) return;
    mutate(text, {
      onSuccess: () => {
        setText((typed) => unsentPart(typed, text));
        onSent();
      },
    });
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
        <Text role="alert" fontSize="$2" color="$red9">
          {problem}
        </Text>
      ) : null}
      <XGroup maxH={tallest}>
        <Input
          flex={1}
          multiline
          height="auto"
          minH={44}
          maxH={tallest}
          py="$3"
          borderWidth={1}
          borderColor={problem ? '$red9' : '$borderColor'}
          placeholder="Message…"
          aria-label="Message"
          aria-invalid={problem !== undefined}
          value={text}
          onChangeText={(typed) => {
            setText(typed);
            if (error) reset();
          }}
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
          aria-disabled={blocked}
          aria-busy={isPending}
          icon={isPending ? <Spinner size="small" color="$color" /> : undefined}
          onPress={send}
        >
          {isPending ? 'Sending…' : 'Send'}
        </Button>
      </XGroup>
    </YStack>
  );
}
