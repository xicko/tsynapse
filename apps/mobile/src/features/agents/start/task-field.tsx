import { t } from '@lingui/core/macro';
import { FieldNote, scale, Text } from '@tsynapse/ui';
import { View, XStack, YStack } from 'tamagui';

import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import type { useAttachments } from '../attachments/use-attachments';
import { MultilineField } from '../multiline-field';
import type { useSuggestions } from '../suggestions/use-suggestions';
import { MicrophoneButton } from '../voice/microphone-button';
import { offersVoice, type useVoice } from '../voice/use-voice';
import { WithVoice } from '../voice/voice-strip';

const promptLimit = 100_000;

type TaskFieldProps = {
  readonly text: string;
  readonly voice: ReturnType<typeof useVoice>;
  readonly attachments: ReturnType<typeof useAttachments>;
  readonly suggestions: ReturnType<typeof useSuggestions>;
  readonly error: string | undefined;
  readonly tried: boolean;
  readonly onChange: (text: string) => void;
  readonly onSubmit: () => void;
};

export function TaskField({
  text,
  voice,
  attachments,
  suggestions,
  error,
  tried,
  onChange,
  onSubmit,
}: TaskFieldProps) {
  const { field, takesKey, onLayout } = suggestions.forField;
  const withVoice = offersVoice && {
    pr: scale.size.true,
    corner: <MicrophoneButton voice={voice} label={t`Speak what it should do`} />,
  };
  const isUploading = tried && !attachments.isUploaded;
  return (
    <YStack gap="$2">
      <WithVoice voice={voice} below>
        <View onLayout={onLayout}>
          <MultilineField
            isDraft
            label={t`What should it do?`}
            value={text}
            onChangeText={onChange}
            onSubmit={onSubmit}
            takesKey={takesKey}
            error={error}
            maxLength={promptLimit}
            minH={scale.size[12]}
            {...withVoice}
            {...field}
          />
        </View>
      </WithVoice>
      <AttachedStrip
        shown={attachments.shown}
        onRemove={attachments.remove}
        onTryAgain={attachments.tryAgain}
      />
      <XStack items="center" gap="$2">
        <AttachButton count={attachments.shown.length} onPicked={attachments.add} />
        <Text fontSize="$2" color="$textMuted">{t`Pictures and files`}</Text>
      </XStack>
      <FieldNote
        error={isUploading ? t`It can start when everything above is uploaded.` : undefined}
      />
    </YStack>
  );
}
