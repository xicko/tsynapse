import { t } from '@lingui/core/macro';
import {
  BottomSheet,
  Problem,
  Reveal,
  SheetButton,
  SheetButtons,
  SteadyCaption,
} from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';

import { ChooseButtons } from './choose-buttons';
import { ChosenList } from './chosen-list';
import { DropZone } from './drop-zone';
import { useFileSpace } from './files-queries';
import { KeepFor, usualKeepSeconds } from './keep-for';
import { rememberTarget } from './last-target';
import type { ChosenFile } from './on-device/types';
import { useOfferedFiles } from './open-upload-sheet';
import { sendFiles } from './send-files';
import { goesStraight, keepQuestion, SendTo } from './send-to';
import { useTransferEngine } from './transfers/use-transfers';
import { useChosenFiles } from './use-chosen-files';
import { useChosenTarget } from './use-chosen-target';
import { useRoomProblem } from './use-room-problem';
import { WakeOffer } from './wake-offer';

const sheetId = 'upload-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'upload-sheet': SheetDefinition<{
      payload: { readonly files: readonly ChosenFile[]; readonly targetId: string | undefined };
    }>;
  }
}

export function UploadSheet({ payload }: SheetProps<'upload-sheet'>) {
  const { hubUrl } = useHub();
  const engine = useTransferEngine();
  const chosen = useChosenFiles(payload?.files ?? []);
  const [keepSeconds, setKeepSeconds] = useState(usualKeepSeconds);
  const [sent, setSent] = useState(false);
  useOfferedFiles(chosen.add, !sent);
  const { files, opening } = chosen;
  const { targets, target, choice, inUse, firstIds, choose } = useChosenTarget(payload?.targetId);
  const straight = goesStraight(target, files);
  const { data: space } = useFileSpace();
  const waiting = { straight, keepSeconds, undeliveredSeconds: space?.undeliveredSeconds };
  const roomProblem = useRoomProblem(files, straight);
  const problem = roomProblem ?? chosen.problem;
  const ready = files.length > 0 && choice !== undefined && !opening && !roomProblem;

  const upload = () => {
    setSent(true);
    chosen.send();
    rememberTarget(hubUrl, target);
    void SheetManager.hide(sheetId);
    void sendFiles(engine, files, { keepSeconds, recipient: target });
  };

  return (
    <BottomSheet id={sheetId} title={t`Upload files`} inWideWindow="wide">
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
          <Reveal open={files.length > 0} inGap="$4">
            <YStack gap="$4">
              <SendTo
                targets={targets}
                selected={target}
                choice={choice}
                inUse={inUse}
                firstIds={firstIds}
                waiting={waiting}
                onSelect={choose}
              />
              <WakeOffer
                computer={target}
                inGap="$4"
                then={
                  files.length > 1
                    ? t`Then the files are sent there by themselves.`
                    : t`Then the file is sent there by itself.`
                }
                send={{ about: JSON.stringify([keepSeconds, files]), sent, ready, go: upload }}
              />
              <KeepFor
                label={keepQuestion(target, waiting)}
                value={keepSeconds}
                onChange={setKeepSeconds}
              />
            </YStack>
          </Reveal>
          <Reveal open={problem !== undefined} inGap="$4">
            <Problem>{problem}</Problem>
          </Reveal>
          <SheetButtons>
            <SheetButton
              icon="dismiss"
              onPress={() => void SheetManager.hide(sheetId)}
            >{t`Cancel`}</SheetButton>
            <SheetButton look="primary" icon="push" disabled={!ready} onPress={upload}>
              <SteadyCaption shown={target ? t`Send` : t`Upload`} others={[t`Send`, t`Upload`]} />
            </SheetButton>
          </SheetButtons>
        </YStack>
      </DropZone>
    </BottomSheet>
  );
}
