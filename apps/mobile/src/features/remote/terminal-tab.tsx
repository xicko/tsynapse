import { Button } from '@tsynapse/ui';
import { Send, Trash2 } from '@tamagui/lucide-icons';
import { useRef, useState } from 'react';
import { Platform, ScrollView, type ScrollViewInstance } from 'react-native';
import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { Input, Text, View, XStack, YStack } from 'tamagui';

import { Problem } from '@/features/devices/problem';

import { CommandCard } from './command-card';
import { useCommands, type CommandRun } from './commands';
import { parseCommand, straightenQuotes } from './parse-command';

const maxWidth = 1000;

function progressOf(runs: readonly CommandRun[]): string {
  return runs.map(({ id, status }) => `${id}${status}`).join();
}

type TerminalTabProps = {
  readonly deviceId: string;
  readonly draft: string;
  readonly onDraft: (text: string) => void;
};

const commandKeyboard = Platform.OS === 'android' ? 'visible-password' : 'ascii-capable';

export function TerminalTab({ deviceId, draft, onDraft }: TerminalTabProps) {
  const { runs, run, clear } = useCommands(deviceId);
  const [problem, setProblem] = useState<string>();
  const transcript = useRef<ScrollViewInstance>(null);
  const followed = useRef('');
  const settled = runs.some(({ status }) => status !== 'pending');

  const edit = (text: string) => {
    onDraft(text);
    setProblem(undefined);
  };

  const submit = () => {
    const text = (Platform.OS === 'ios' ? straightenQuotes(draft) : draft).trim();
    if (text === '') return;
    const parsed = parseCommand(text);
    if (parsed.words === undefined) {
      setProblem(parsed.problem);
      return;
    }
    edit('');
    run(text, parsed.words);
  };

  const followNewest = () => {
    const progress = progressOf(runs);
    if (followed.current === progress) return;
    followed.current = progress;
    transcript.current?.scrollToEnd({ animated: false });
  };

  return (
    <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
      <YStack flex={1} width="100%" maxW={maxWidth} self="center" px="$3" pb="$3" gap="$3">
        <ScrollView
          ref={transcript}
          onContentSizeChange={followNewest}
          keyboardShouldPersistTaps="handled"
          contentContainerStyle={{
            flexGrow: 1,
            justifyContent: 'flex-end',
            gap: 10,
            paddingTop: 12,
          }}
        >
          {runs.map((shown) => (
            <CommandCard key={shown.id} run={shown} onReuse={edit} />
          ))}
          {runs.length > 0 ? null : (
            <View flex={1} items="center" justify="center" py="$8">
              <Text text="center" color="$textMuted">
                No output yet. Start by sending a command.
              </Text>
            </View>
          )}
        </ScrollView>
        <Problem message={problem} />
        <XStack gap="$2" items="center">
          {settled ? (
            <Button
              width={44}
              height={44}
              p={0}
              icon={Trash2}
              aria-label="Clear output"
              onPress={clear}
            />
          ) : null}
          <Input
            flex={1}
            aria-label="ADB command"
            aria-invalid={problem !== undefined}
            placeholder="adb shell getprop ro.product.model"
            value={draft}
            onChangeText={edit}
            onSubmitEditing={submit}
            submitBehavior="submit"
            returnKeyType="send"
            autoCorrect={false}
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            keyboardType={commandKeyboard}
          />
          <Button
            width={44}
            height={44}
            p={0}
            icon={Send}
            aria-label="Send command"
            onPress={submit}
          />
        </XStack>
      </YStack>
    </KeyboardAvoidingView>
  );
}
