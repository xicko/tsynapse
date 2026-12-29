import { t } from '@lingui/core/macro';
import { BottomSheet, Problem, Reveal } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { bundlesInPlace, keysOf } from '../files/bundles';
import { ChooseButtons } from '../files/choose-buttons';
import { ChosenList } from '../files/chosen-list';
import { DropZone } from '../files/drop-zone';
import type { ChosenFile } from '../files/on-device/types';
import { useOfferedFiles } from '../files/open-upload-sheet';
import { sendBundles } from '../files/send-files';
import { goesStraight } from '../files/send-to';
import { useTransferEngine } from '../files/transfers/use-transfers';
import { useChosenFiles } from '../files/use-chosen-files';
import { useRecipients } from '../files/use-recipients';
import { useRoomProblem } from '../files/use-room-problem';

import { useExplorerOf } from './explorer-queries';
import type { Spot } from './spot';
import { inASentence } from './troubles';

const sheetId = 'upload-into-sheet';
const onlyPassesTheHub = 60 * 60;

type IntoFolder = {
  readonly into: Spot;
  readonly folderName: string;
  readonly files: readonly ChosenFile[];
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'upload-into-sheet': SheetDefinition<{ payload: IntoFolder }>;
  }
}

function UploadForm({ into, files: first }: IntoFolder) {
  const engine = useTransferEngine();
  const { expectFiles } = useExplorerOf(into.deviceId);
  const target = useRecipients().find(({ id }) => id === into.deviceId);
  const chosen = useChosenFiles(first);
  const { files, opening } = chosen;
  const form = useSheetForm({ sheetId, fields: [], failed: t`Nothing was sent` });
  useOfferedFiles(chosen.add, !form.busy);
  const roomProblem = useRoomProblem(files, goesStraight(target, files));
  const problem = roomProblem ?? chosen.problem;
  const isReady = files.length > 0 && target !== undefined && !opening && !roomProblem;

  const send = () =>
    void form.save(async () => {
      if (!expectFiles || !target) return undefined;
      const bundles = bundlesInPlace(files);
      await expectFiles(into, keysOf(bundles)).catch((error: unknown) => {
        throw inASentence(error);
      });
      if (chosen.send()) {
        void sendBundles(engine, bundles, { keepSeconds: onlyPassesTheHub, recipient: target });
      }
      return undefined;
    });

  return (
    <DropZone onFiles={chosen.add} onRefused={chosen.setProblem}>
      <YStack gap="$4">
        <Reveal open={files.length > 0} follows inGap="$4">
          <YStack gap="$4">
            <ChosenList files={files} onRemove={chosen.remove} />
          </YStack>
        </Reveal>
        <ChooseButtons
          opening={opening}
          small={files.length > 0}
          onPress={() => void chosen.open()}
          onFolder={chosen.openFolder}
        />
        <Reveal open={problem !== undefined} inGap="$4">
          <Problem>{problem}</Problem>
        </Reveal>
        <FormButtons
          submitLabel={t`Upload`}
          icon="push"
          busy={form.busy}
          disabled={!isReady}
          problem={form.formProblem}
          onCancel={form.cancel}
          onSubmit={send}
        />
      </YStack>
    </DropZone>
  );
}

export function UploadIntoSheet({ payload }: SheetProps<'upload-into-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title={t`Upload files`}
      subtitle={payload && t`To ${{ name: payload.folderName }}`}
      inWideWindow="wide"
    >
      {payload ? <UploadForm {...payload} /> : null}
    </BottomSheet>
  );
}
