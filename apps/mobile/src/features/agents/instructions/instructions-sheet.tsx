import { t } from '@lingui/core/macro';
import { ApiError, type AgentInstructionFile } from '@tsynapse/api';
import { Copy } from '@tamagui/lucide-icons';
import { BottomSheet, Button, codeFont, scale, Section, Text } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { copyText } from '@/components/copy-text';
import { FormButtons } from '@/components/form-buttons';
import { revealHidden } from '@/components/plain-text';
import { useSheetForm } from '@/components/use-sheet-form';
import { openSheet } from '@/sheets/open-sheet';

import { MultilineField } from '../multiline-field';

import { useReadAgain, useSaveInstructions, type InstructionsPlace } from './instruction-queries';

const sheetId = 'instructions-sheet';
const textLimit = 131_072;
const changedMeanwhile = 412;

type InstructionsRequest = {
  readonly place: InstructionsPlace;
  readonly file: AgentInstructionFile;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'instructions-sheet': SheetDefinition<{ payload: InstructionsRequest }>;
  }
}

export function openInstructions(place: InstructionsPlace, file: AgentInstructionFile) {
  void openSheet(sheetId, { place, file });
}

function Written({ texts }: { readonly texts: readonly string[] }) {
  return texts.map((text) => (
    <Section key={text} label={t`What you wrote`}>
      <YStack gap="$2" items="flex-start">
        <YStack self="stretch" bg="$field" rounded="$5" p="$3">
          <Text select="text" fontSize="$2" wordWrap="break-word" style={{ fontFamily: codeFont }}>
            {text}
          </Text>
        </YStack>
        <Button icon={Copy} onPress={() => void copyText(text, t`Text`)}>{t`Copy`}</Button>
      </YStack>
    </Section>
  ));
}

function InstructionsForm({ place, file }: InstructionsRequest) {
  const [text, setText] = useState(file.text);
  const [read, setRead] = useState(file);
  const [written, setWritten] = useState<readonly string[]>([]);
  const readAgain = useReadAgain(place);
  const { mutateAsync } = useSaveInstructions();
  const form = useSheetForm({ sheetId, fields: ['text'], failed: t`Not saved` });

  const takeNewer = async (refusal: ApiError) => {
    const newer = await readAgain(file);
    if (!newer || newer.obstacle) throw refusal;
    if (newer.text === text) return;
    setWritten((before) => [text, ...before]);
    setRead(newer);
    setText(newer.text);
    throw new ApiError(changedMeanwhile, {
      type: 'about:blank',
      detail: t`The file changed on the computer. This is its new text. Add what is missing from yours and save again.`,
    });
  };

  const save = () =>
    void form.save(async () => {
      try {
        await mutateAsync({
          nodeId: place.nodeId,
          name: file.name,
          text,
          ...(file.personal || !place.directory ? {} : { directory: place.directory }),
          ...(read.version ? { version: read.version } : {}),
        });
      } catch (error) {
        if (!(error instanceof ApiError) || error.status !== changedMeanwhile) throw error;
        await takeNewer(error);
      }
      return undefined;
    });

  return (
    <>
      <MultilineField
        label={t`Text`}
        value={text}
        onChangeText={(typed) => {
          form.forget('text');
          setText(typed);
        }}
        onSubmit={save}
        error={form.problems.text}
        maxLength={textLimit}
        minH={scale.size[12]}
        mostLines={20}
        readOnly={form.busy}
      />
      <Written texts={written} />
      <FormButtons
        submitLabel={t`Save`}
        icon="agree"
        busy={form.busy}
        disabled={text === read.text}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

export function InstructionsSheet({ payload }: SheetProps<'instructions-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title={payload?.file.name ?? t`Instructions`}
      subtitle={payload ? revealHidden(payload.file.path) : undefined}
      fillsPhone
    >
      {payload ? <InstructionsForm {...payload} /> : null}
    </BottomSheet>
  );
}
