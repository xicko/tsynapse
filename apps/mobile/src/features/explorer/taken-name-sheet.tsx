import { t } from '@lingui/core/macro';
import { CopyPlus, Folder, Replace, SkipForward } from '@tamagui/lucide-icons';
import { BottomSheet, Button, Section } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { FileRow } from '../files/file-row';

import { useFactsOf } from './entry-text';
import { useExplorerOf, useJobs } from './explorer-queries';
import type { Entry, JobQuestion, WhenThere } from './provider';
import { opensAsFolder } from './spot';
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

const answers = [
  { whenThere: 'both', label: t`Keep both`, icon: CopyPlus },
  { whenThere: 'replace', label: t`Replace`, icon: Replace },
  { whenThere: 'skip', label: t`Skip`, icon: SkipForward },
] as const;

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
  const { refetch } = useJobs(deviceId);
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
      <Checkbox label={t`The same for all others`} value={forAll} onChange={setForAll} />
      <YStack gap="$2">
        {answers.map(({ whenThere, label, icon }) => (
          <Button
            key={whenThere}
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
