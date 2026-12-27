import { t } from '@lingui/core/macro';
import { GroupPart, Reveal, Row, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useBelongsHere, type WhenItComes } from '@/queries/arrives-together';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';

import { commandsOn } from './commands';
import { JobRow } from './job-row';
import { useJobs } from './jobs-queries';

type ComputerCommandsProps = {
  readonly deviceId: string;
  readonly now: number;
  readonly onlyIf?: WhenItComes;
};

export function ComputerCommands({ deviceId, now, onlyIf }: ComputerCommandsProps) {
  const jobs = useJobs();
  useTellMissing(jobs, t`commands`);
  const nodes = useNodes();
  const node = nodes.data?.find(({ id }) => id === deviceId);
  const mayHaveOne = node?.capabilities.includes('terminal') === true;
  const commands = commandsOn(jobs.data ?? [], deviceId);
  const isFirstLoad = [jobs, nodes].some(({ isLoading, isFetched }) => isLoading && !isFetched);
  const belongsHere = useBelongsHere(!isFirstLoad && (mayHaveOne || commands.length > 0), onlyIf);
  return (
    <Reveal open={belongsHere} inGap="$4" follows>
      <Section label={t`Commands`}>
        <YStack>
          {commands.map((job, index) => (
            <GroupPart
              key={job.id}
              first={index === 0}
              last={!mayHaveOne && index === commands.length - 1}
            >
              <JobRow job={job} now={now} saysWhere={false} />
            </GroupPart>
          ))}
          {mayHaveOne ? (
            <GroupPart last first={commands.length === 0}>
              <Row
                title={t`Add a command`}
                detail={
                  commands.length > 0 ? undefined : t`Save it once, then run it with one press`
                }
                icon="add"
                trailing={null}
                onPress={() => void openSheet('job-sheet', { commandOn: deviceId })}
              />
            </GroupPart>
          ) : null}
        </YStack>
      </Section>
    </Reveal>
  );
}
