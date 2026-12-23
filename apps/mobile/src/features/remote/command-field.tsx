import { Button, useTypedText } from '@tsynapse/ui';
import { Send, Trash2 } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { Input, XStack } from 'tamagui';

import { useRecall } from './recall';

const commandKeyboard = Platform.OS === 'android' ? 'visible-password' : 'ascii-capable';

type CommandFieldProps = {
  readonly deviceId: string;
  readonly draft: string;
  readonly invalid: boolean;
  readonly sending: boolean;
  readonly onDraft: (text: string) => void;
  readonly onSubmit: () => void;
  readonly onClear: (() => void) | undefined;
};

export function CommandField({
  deviceId,
  draft,
  invalid,
  sending,
  onDraft,
  onSubmit,
  onClear,
}: CommandFieldProps) {
  useTypedText(draft);
  const { recall, forgetPlace } = useRecall(deviceId, draft, onDraft);
  const submit = () => {
    forgetPlace();
    onSubmit();
  };
  return (
    <XStack gap="$2" items="center">
      {onClear ? (
        <Button
          width={44}
          height={44}
          p={0}
          icon={Trash2}
          aria-label="Clear output"
          onPress={onClear}
        />
      ) : null}
      <Input
        flex={1}
        aria-label="ADB command"
        aria-invalid={invalid}
        placeholder="adb shell getprop ro.product.model"
        value={draft}
        onChangeText={(text) => {
          forgetPlace();
          onDraft(text);
        }}
        onKeyPress={recall}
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
        busy={sending}
        onPress={submit}
      />
    </XStack>
  );
}
