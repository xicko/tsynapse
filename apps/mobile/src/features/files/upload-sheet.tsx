import { t } from '@lingui/core/macro';
import { FileUp, FolderUp } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  Button,
  Problem,
  Reveal,
  SheetButton,
  SheetButtons,
  SmoothHeight,
  SteadyCaption,
} from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { Platform } from 'react-native';
import { YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';

import { bundlesOf } from './bundles';
import { ChosenList } from './chosen-list';
import { DropZone } from './drop-zone';
import { formatBytes } from './file-facts';
import { useFileSpace } from './files-queries';
import { KeepFor, usualKeepSeconds } from './keep-for';
import { rememberTarget } from './last-target';
import { mostFiles, tooMany } from './on-device/dropped-files';
import type { ChosenFile } from './on-device/types';
import { useOfferedFiles } from './open-upload-sheet';
import { sendFiles } from './send-files';
import { goesStraight, keepQuestion, SendTo } from './send-to';
import { useTransferEngine } from './transfers/use-transfers';
import { useChosenFiles } from './use-chosen-files';
import { useChosenTarget } from './use-chosen-target';
import { WakeOffer } from './wake-offer';

const sheetId = 'upload-sheet';
const largestFile = 64 * 1024 ** 3;

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'upload-sheet': SheetDefinition<{
      payload: { readonly files: readonly ChosenFile[]; readonly targetId: string | undefined };
    }>;
  }
}

function useRoomProblem(files: readonly ChosenFile[], straight: boolean): string | undefined {
  const { data: space } = useFileSpace();
  const tooLarge = files.find(({ sizeBytes }) => sizeBytes > largestFile);
  if (tooLarge) {
    return t`A file can have up to ${{ bytes: formatBytes(largestFile) }}. "${{ name: tooLarge.name }}" is larger.`;
  }
  const tooFull = bundlesOf(files).find((bundle) => bundle.files.length > mostFiles);
  if (tooFull) return tooMany(tooFull.files.length);
  if (straight) return undefined;
  const needed = files.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);
  if (!space || needed <= space.availableBytes) return undefined;
  return t`This needs ${{ needed: formatBytes(needed) }}, and the hub has ${{ free: formatBytes(space.availableBytes) }} free.`;
}

type ChooseButtonsProps = {
  readonly opening: boolean;
  readonly small: boolean;
  readonly onPress: () => void;
  readonly onFolder: (() => void) | undefined;
};

function ChooseButtons({ opening, small, onPress, onFolder }: ChooseButtonsProps) {
  const hint = Platform.OS === 'web' ? t`Choose files or drop them here` : t`Choose files`;
  return (
    <SmoothHeight>
      <YStack gap="$2">
        <Button
          height={small ? undefined : '$12'}
          borderWidth="$line.hairline"
          borderStyle="dashed"
          borderColor="$borderStrong"
          bg="$surface"
          flexDirection={small ? 'row' : 'column'}
          icon={<FileUp color="$textMuted" />}
          busy={opening}
          onPress={onPress}
        >
          {opening ? t`Opening…` : small ? t`Choose more files` : hint}
        </Button>
        {onFolder ? (
          <Button
            look="outline"
            icon={<FolderUp color="$textMuted" />}
            onPress={onFolder}
          >{t`Choose a folder`}</Button>
        ) : null}
      </YStack>
    </SmoothHeight>
  );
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
