import { Button, Problem } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { View, YStack } from 'tamagui';

import { givesWay } from '@/components/giving-way';
import { useCaret } from '@/drafts/use-caret';
import { MicrophoneButton } from '@/features/agents/voice/microphone-button';
import { offersVoice, useVoice } from '@/features/agents/voice/use-voice';
import { WithVoice } from '@/features/agents/voice/voice-strip';

import { lengthOf, longestNote } from './note-text';
import { mostWaiting } from './waiting/waiting-store';

const tallest = 220;

type NoteComposerProps = {
  readonly draftName: string;
  readonly text: string;
  readonly full: boolean;
  readonly onChange: (text: string) => void;
  readonly onSend: (text: string) => void;
};

function problemOf(length: number, full: boolean): string | undefined {
  if (length > longestNote) {
    return `This message has ${length.toLocaleString('en')} characters. The limit is ${longestNote.toLocaleString('en')}.`;
  }
  return full ? `${mostWaiting} messages already wait for the hub.` : undefined;
}

export function NoteComposer({ draftName, text, full, onChange, onSend }: NoteComposerProps) {
  const caret = useCaret(draftName);
  const voice = useVoice(draftName);
  const problem = problemOf(lengthOf(text), full);
  const blocked = problem !== undefined || !text.trim();

  const send = () => {
    if (!blocked) onSend(text);
  };

  return (
    <YStack gap="$2">
      {problem ? <Problem>{problem}</Problem> : null}
      <WithVoice voice={voice} tallest={tallest}>
        <View shrink={givesWay.early} minH="$true">
          <FieldWithEnd
            isDraft
            label="Message"
            labelShown={false}
            placeholder="Message…"
            wrong={problem !== undefined}
            value={text}
            onChangeText={onChange}
            tallest={tallest}
            onSubmit={send}
            {...caret}
            end={
              <>
                {offersVoice ? (
                  <View width="$true" height="$true">
                    <MicrophoneButton voice={voice} label="Speak a message" />
                  </View>
                ) : null}
                <Button disabled={blocked} onPress={send}>
                  Send
                </Button>
              </>
            }
          />
        </View>
      </WithVoice>
    </YStack>
  );
}
