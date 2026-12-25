import { FileUp, FolderUp, Upload } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  Button,
  Reveal,
  SheetButton,
  SheetButtons,
  SmoothHeight,
  SteadyCaption,
} from '@tsynapse/ui';
import { useState } from 'react';
import { Platform } from 'react-native';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { useHub } from '@/hub/hub-session';

import { bundlesOf, mostInGroup } from './bundles';
import { ChosenList } from './chosen-list';
import { DropZone } from './drop-zone';
import { formatBytes } from './file-facts';
import { useFileSpace } from './files-queries';
import { KeepFor, usualKeepSeconds } from './keep-for';
import { rememberTarget } from './last-target';
import type { ChosenFile } from './on-device/types';
import { sendFiles } from './send-files';
import { goesStraight, keepQuestion, SendTo } from './send-to';
import { useTransferEngine } from './transfers/use-transfers';
import { useChosenFiles } from './use-chosen-files';
import { useChosenTarget } from './use-chosen-target';
import { WakeOffer } from './wake-offer';

const sheetId = 'upload-sheet';
const largestFile = 64 * 1024 ** 3;
const shareOfScreen = 0.7;

declare module 'react-native-actions-sheet' {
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
    return `A file can have up to ${formatBytes(largestFile)}. "${tooLarge.name}" is larger.`;
  }
  if (bundlesOf(files).some((bundle) => bundle.files.length > mostInGroup)) {
    return `Up to ${mostInGroup} files go at once. Make an archive of them and send that.`;
  }
  if (straight) return undefined;
  const needed = files.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);
  if (!space || needed <= space.availableBytes) return undefined;
  return `This needs ${formatBytes(needed)}, and the hub has ${formatBytes(space.availableBytes)} free.`;
}

type ChooseButtonsProps = {
  readonly opening: boolean;
  readonly small: boolean;
  readonly onPress: () => void;
  readonly onFolder: (() => void) | undefined;
};

function ChooseButtons({ opening, small, onPress, onFolder }: ChooseButtonsProps) {
  const hint = Platform.OS === 'web' ? 'Choose files or drop them here' : 'Choose files';
  return (
    <SmoothHeight>
      <YStack gap="$2">
        <Button
          height={small ? undefined : 160}
          borderWidth={1}
          borderStyle="dashed"
          borderColor="$borderStrong"
          bg="$surface"
          flexDirection={small ? 'row' : 'column'}
          icon={<FileUp color="$textMuted" />}
          busy={opening}
          onPress={onPress}
        >
          {opening ? 'Opening…' : small ? 'Choose more files' : hint}
        </Button>
        {onFolder ? (
          <Button look="outline" icon={<FolderUp color="$textMuted" />} onPress={onFolder}>
            Choose a folder
          </Button>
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
  const { files, opening } = chosen;
  const { targets, target, choice, firstId, choose } = useChosenTarget(payload?.targetId);
  const straight = goesStraight(target);
  const { data: space } = useFileSpace();
  const waiting = { keepSeconds, undeliveredSeconds: space?.undeliveredSeconds };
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
    <BottomSheet id={sheetId} title="Upload files" inWideWindow="wide">
      <DropZone onFiles={chosen.add} onRefused={chosen.setProblem}>
        <SheetScroll shareOfScreen={shareOfScreen}>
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
                firstId={firstId}
                waiting={waiting}
                onSelect={choose}
              />
              <WakeOffer
                computer={target}
                inGap="$4"
                then={
                  files.length > 1
                    ? 'Then the files go there by themselves.'
                    : 'Then the file goes there by itself.'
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
            <Text role="alert" fontSize="$3" color="$dangerText">
              {problem}
            </Text>
          </Reveal>
          <SheetButtons>
            <Button onPress={() => void SheetManager.hide(sheetId)}>Cancel</Button>
            <SheetButton
              look="primary"
              icon={Upload}
              disabled={!ready}
              opacity={ready ? 1 : 0.5}
              onPress={upload}
            >
              <SteadyCaption shown={target ? 'Send' : 'Upload'} others={['Send', 'Upload']} />
            </SheetButton>
          </SheetButtons>
        </SheetScroll>
      </DropZone>
    </BottomSheet>
  );
}
