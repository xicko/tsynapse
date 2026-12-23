import { FileUp, Upload, X } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  Button,
  SheetButton,
  SheetButtons,
  showToast,
  useSheetScrollLimit,
} from '@tsynapse/ui';
import { useEffect, useRef, useState } from 'react';
import { Platform } from 'react-native';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';

import { DropZone } from './drop-zone';
import { formatBytes } from './file-facts';
import { FileRow } from './file-row';
import { useFileSpace } from './files-queries';
import { KeepFor, usualKeepSeconds } from './keep-for';
import { lastTarget, rememberTarget } from './last-target';
import { chooseFiles } from './on-device/sources';
import { FullDeviceError, type ChosenFile } from './on-device/types';
import { goesStraight, keepQuestion, SendTo } from './send-to';
import { useTransferEngine } from './transfers/use-transfers';
import { useComputers } from './use-computers';
import { WakeOffer } from './wake-offer';

const sheetId = 'upload-sheet';
const largestFile = 64 * 1024 ** 3;
const shareOfScreen = 0.7;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'upload-sheet': SheetDefinition<{ payload: readonly ChosenFile[] }>;
  }
}

function tellNotSent({ name }: ChosenFile, error: unknown) {
  const title =
    error instanceof FullDeviceError
      ? 'This phone has no room for a copy of this file'
      : 'This file could not be opened';
  showToast({ title, message: name, tone: 'error' });
}

function useRoomProblem(files: readonly ChosenFile[], straight: boolean): string | undefined {
  const { data: space } = useFileSpace();
  const tooLarge = files.find(({ sizeBytes }) => sizeBytes > largestFile);
  if (tooLarge) {
    return `A file can have up to ${formatBytes(largestFile)}. "${tooLarge.name}" is larger.`;
  }
  if (straight) return undefined;
  const needed = files.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);
  if (!space || needed <= space.availableBytes) return undefined;
  return `This needs ${formatBytes(needed)}, and the hub has ${formatBytes(space.availableBytes)} free.`;
}

function useChosenFiles(first: readonly ChosenFile[]) {
  const [files, setFiles] = useState(first);
  const [opening, setOpening] = useState(false);
  const [problem, setProblem] = useState<string>();
  const unsent = useRef<ReadonlySet<ChosenFile>>(new Set(first));
  const closed = useRef(false);

  useEffect(() => {
    closed.current = false;
    return () => {
      closed.current = true;
      for (const file of unsent.current) file.discard();
    };
  }, []);

  const add = (more: readonly ChosenFile[]) => {
    if (closed.current) {
      for (const file of more) file.discard();
      return;
    }
    unsent.current = new Set([...unsent.current, ...more]);
    setProblem(undefined);
    setFiles((known) => [...known, ...more]);
  };
  const choose = async () => {
    setOpening(true);
    setProblem(undefined);
    try {
      add(await chooseFiles({ multiple: true }));
    } catch {
      setProblem('The files could not be opened.');
    } finally {
      setOpening(false);
    }
  };
  const remove = (file: ChosenFile) => {
    unsent.current = new Set([...unsent.current].filter((other) => other !== file));
    file.discard();
    setFiles((known) => known.filter((other) => other !== file));
  };
  const send = () => {
    unsent.current = new Set();
  };
  return { files, opening, problem, setProblem, add, choose, remove, send };
}

type ChooseButtonProps = {
  readonly opening: boolean;
  readonly small: boolean;
  readonly onPress: () => void;
};

function ChooseButton({ opening, small, onPress }: ChooseButtonProps) {
  const hint = Platform.OS === 'web' ? 'Choose files or drop them here' : 'Choose files';
  return (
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
  );
}

export function UploadSheet({ payload }: SheetProps<'upload-sheet'>) {
  const { hubUrl } = useHub();
  const engine = useTransferEngine();
  const maxHeight = useSheetScrollLimit(shareOfScreen);
  const chosen = useChosenFiles(payload ?? []);
  const [keepSeconds, setKeepSeconds] = useState(usualKeepSeconds);
  const { files, opening } = chosen;
  const computers = useComputers();
  const [firstId] = useState(() => lastTarget(hubUrl));
  const [computerId, setComputerId] = useState(firstId);
  const computer = computers.find(({ id }) => id === computerId);
  const straight = goesStraight(computer);
  const { data: space } = useFileSpace();
  const waiting = { keepSeconds, undeliveredSeconds: space?.undeliveredSeconds };
  const roomProblem = useRoomProblem(files, straight);
  const problem = roomProblem ?? chosen.problem;
  const ready = files.length > 0 && !opening && !roomProblem;

  const upload = () => {
    chosen.send();
    rememberTarget(hubUrl, computerId);
    void SheetManager.hide(sheetId);
    for (const file of files) {
      engine
        .upload(file, keepSeconds, computer)
        .catch((error: unknown) => tellNotSent(file, error));
    }
  };

  return (
    <BottomSheet id={sheetId} title="Upload files" inWideWindow="wide">
      <DropZone onFiles={chosen.add} onRefused={chosen.setProblem}>
        <ScrollView style={{ maxHeight }}>
          <YStack gap="$4" pb="$2">
            {files.map((file, index) => (
              <FileRow
                key={`${index}-${file.name}`}
                name={file.name}
                mediaType={file.mediaType}
                detail={formatBytes(file.sizeBytes)}
              >
                <Button
                  look="ghost"
                  width={44}
                  p={0}
                  icon={X}
                  aria-label={`Leave out ${file.name}`}
                  onPress={() => chosen.remove(file)}
                />
              </FileRow>
            ))}
            <ChooseButton
              opening={opening}
              small={files.length > 0}
              onPress={() => void chosen.choose()}
            />
            {files.length > 0 ? (
              <>
                <SendTo
                  computers={computers}
                  selected={computer}
                  firstId={firstId}
                  waiting={waiting}
                  onSelect={setComputerId}
                />
                <WakeOffer computer={computer} />
                <KeepFor
                  label={keepQuestion(computer, waiting)}
                  value={keepSeconds}
                  onChange={setKeepSeconds}
                />
              </>
            ) : null}
            {problem ? (
              <Text role="alert" fontSize="$3" color="$dangerText">
                {problem}
              </Text>
            ) : null}
            <SheetButtons>
              <Button onPress={() => void SheetManager.hide(sheetId)}>Cancel</Button>
              <SheetButton
                look="primary"
                icon={Upload}
                disabled={!ready}
                opacity={ready ? 1 : 0.5}
                onPress={upload}
              >
                {computer ? 'Send' : 'Upload'}
              </SheetButton>
            </SheetButtons>
          </YStack>
        </ScrollView>
      </DropZone>
    </BottomSheet>
  );
}
