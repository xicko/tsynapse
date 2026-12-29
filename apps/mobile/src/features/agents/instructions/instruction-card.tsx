import { t } from '@lingui/core/macro';
import type { AgentInstructionFile } from '@tsynapse/api';
import { PenLine } from '@tamagui/lucide-icons';
import { Button, Card, IconButton, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

import { AnswerText } from '../text/answer-text';

const obstacles: Readonly<Record<NonNullable<AgentInstructionFile['obstacle']>, string>> = {
  elsewhere: t`This file leads to a place where agents may not work, so it is not shown.`,
  large: t`This file is too large to show here.`,
  unreadable: t`This file cannot be read as text.`,
};

type InstructionCardProps = {
  readonly file: AgentInstructionFile;
  readonly sameAs: string | undefined;
  readonly onEdit: () => void;
};

function Content({ file, sameAs, onEdit }: InstructionCardProps) {
  if (file.obstacle) return <Text color="$textMuted">{obstacles[file.obstacle]}</Text>;
  if (!file.version) {
    return (
      <YStack gap="$3" items="flex-start">
        <Text color="$textMuted">{t`This file does not exist yet.`}</Text>
        <Button icon={PenLine} aria-haspopup="dialog" onPress={onEdit}>{t`Write it`}</Button>
      </YStack>
    );
  }
  if (sameAs) return <Text color="$textMuted">{t`The same file as ${sameAs}.`}</Text>;
  if (file.text.trim() === '') return <Text color="$textMuted">{t`This file is empty.`}</Text>;
  return <AnswerText what="document">{file.text}</AnswerText>;
}

export function InstructionCard(props: InstructionCardProps) {
  const { file, sameAs, onEdit } = props;
  const isEditable = file.version !== undefined && !file.obstacle && !sameAs;
  return (
    <Card gap="$3" role="group" aria-label={file.name}>
      <XStack items="center" gap="$2">
        <YStack flex={1} minW={0}>
          <Text role="heading" fontWeight="600">
            {file.name}
          </Text>
          <PlainText code fontSize="$2" color="$textMuted">
            {file.path}
          </PlainText>
        </YStack>
        {isEditable ? (
          <IconButton
            label={t`Edit ${{ name: file.name }}`}
            icon={PenLine}
            aria-haspopup="dialog"
            onPress={onEdit}
          />
        ) : null}
      </XStack>
      <Content {...props} />
    </Card>
  );
}
