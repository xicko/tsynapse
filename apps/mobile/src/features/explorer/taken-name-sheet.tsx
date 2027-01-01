import { t } from '@lingui/core/macro';
import { CopyPlus, Folder, Replace, SkipForward } from '@tamagui/lucide-icons';
import { BottomSheet, Button, pictures, Section, Text } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { FileRow } from '../files/file-row';

import { useFactsOf } from './entry-text';
import { useExplorerOf, useJobs } from './explorer-queries';
import type { Entry, Job, JobQuestion, WhenThere } from './provider';
import { here, opensAsFolder } from './spot';
import { useStartedJobsStore } from './started-jobs';

const sheetId = 'taken-name-sheet';

type Asked = {
  readonly deviceId: string;
  readonly jobId: string;
  readonly question: JobQuestion;
};

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'taken-name-sheet': SheetDefinition<{ payload: Asked }>;
  }
}

const keepBoth = { whenThere: 'both', label: t`Keep both`, icon: CopyPlus } as const;
const replace = { whenThere: 'replace', label: t`Replace`, icon: Replace } as const;
const join = { whenThere: 'replace', label: t`Join the folders`, icon: pictures.join } as const;
const skip = { whenThere: 'skip', label: t`Skip`, icon: SkipForward } as const;

const isFolder = ({ kind }: Entry) => kind === 'folder';

function answersTo({ here: arrives, there }: JobQuestion) {
  if (isFolder(arrives) !== isFolder(there)) return [keepBoth, skip];
  return [keepBoth, isFolder(there) ? join : replace, skip];
}

function isTheOnlyOne({ files, doneFiles, itemCount, names }: Job, { here: arrives }: JobQuestion) {
  if (isFolder(arrives)) return false;
  if (files !== undefined) return files - doneFiles <= 1;
  return itemCount === 1 && names.includes(arrives.name);
}

function OneOfTwo({ label, entry }: { readonly label: string; readonly entry: Entry }) {
  const facts = useFactsOf(entry);
  return (
    <Section label={label}>
      <FileRow name={entry.name} icon={opensAsFolder(entry) ? Folder : undefined} detail={facts} />
    </Section>
  );
}

function Choices({ deviceId, jobId, question }: Asked) {
  const { changes } = useExplorerOf(deviceId);
  const { data, refetch } = useJobs(deviceId);
  const job = data?.find(({ id }) => id === jobId);
  const touch = useStartedJobsStore((state) => state.touch);
  const [forAll, setForAll] = useState(false);
  const [given, setGiven] = useState<WhenThere>();

  const answer = async (whenThere: WhenThere) => {
    setGiven(whenThere);
    try {
      await changes?.answer(deviceId, jobId, { whenThere, forAll });
      touch(jobId);
      await SheetManager.hide(sheetId);
    } catch (error) {
      setGiven(undefined);
      showFailure(t`The answer did not arrive`, error);
    }
    void refetch();
  };

  return (
    <YStack gap="$4" pb="$2">
      <OneOfTwo label={t`There now`} entry={question.there} />
      <OneOfTwo label={t`Arrives`} entry={question.here} />
      {isFolder(question.here) && isFolder(question.there) && deviceId !== here ? (
        <Text fontSize="$2" color="$textMuted">
          {t`When you join them, a file with the same name in both is replaced.`}
        </Text>
      ) : null}
      {job && isTheOnlyOne(job, question) ? null : (
        <Checkbox label={t`The same for all others`} value={forAll} onChange={setForAll} />
      )}
      <YStack gap="$2">
        {answersTo(question).map(({ whenThere, label, icon }) => (
          <Button
            key={whenThere}
            look="outline"
            icon={icon}
            busy={given === whenThere}
            disabled={given !== undefined && given !== whenThere}
            onPress={() => void answer(whenThere)}
          >
            {label}
          </Button>
        ))}
      </YStack>
    </YStack>
  );
}

export function TakenNameSheet({ payload }: SheetProps<'taken-name-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title={t`This name is there already`}
      subtitle={payload?.question.name}
    >
      {payload ? <Choices {...payload} /> : null}
    </BottomSheet>
  );
}
