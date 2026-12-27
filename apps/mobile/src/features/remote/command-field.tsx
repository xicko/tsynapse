import { t } from '@lingui/core/macro';
import { IconButton } from '@tsynapse/ui';
import { FieldWithEnd } from '@tsynapse/ui/fields/field-with-end';
import { Send, Trash2 } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { View, XStack } from 'tamagui';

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
  const { recall, forgetPlace } = useRecall(deviceId, draft, onDraft);
  const submit = () => {
    forgetPlace();
    onSubmit();
  };
  return (
    <XStack gap="$2" items="center">
      {onClear ? (
        <IconButton label={t`Clear output`} icon={Trash2} look="secondary" onPress={onClear} />
      ) : null}
      <View flex={1} minW={0}>
        <FieldWithEnd
          label={t`ADB command`}
          labelShown={false}
          wrong={invalid}
          placeholder="adb shell getprop ro.product.model"
          value={draft}
          onChangeText={(text) => {
            forgetPlace();
            onDraft(text);
          }}
          onKeyPress={recall}
          onSubmit={submit}
          returnKeyType="send"
          autoCorrect={false}
          autoComplete="off"
          autoCapitalize="none"
          spellCheck={false}
          keyboardType={commandKeyboard}
          end={<IconButton label={t`Send command`} icon={Send} busy={sending} onPress={submit} />}
        />
      </View>
    </XStack>
  );
}
