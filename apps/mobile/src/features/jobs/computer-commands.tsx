import { Plus } from '@tamagui/lucide-icons';
import { GroupPart, Reveal, Row, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useNode } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { openSheet } from '@/sheets/open-sheet';

import { commandsOn } from './commands';
import { JobRow } from './job-row';
import { useJobs } from './jobs-queries';

type ComputerCommandsProps = { readonly deviceId: string; readonly now: number };

export function ComputerCommands({ deviceId, now }: ComputerCommandsProps) {
  const jobs = useJobs();
  useTellMissing(jobs, 'commands');
  const mayHaveOne = useNode(deviceId)?.capabilities.includes('terminal') === true;
  const commands = commandsOn(jobs.data ?? [], deviceId);
  return (
    <Reveal open={mayHaveOne || commands.length > 0} inGap="$4">
      <Section label="Commands">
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
                title="Add a command"
                detail={
                  commands.length > 0 ? undefined : 'Save it once, then run it with one press'
                }
                icon={Plus}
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
