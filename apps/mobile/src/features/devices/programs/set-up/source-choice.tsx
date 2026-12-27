import type { RememberedComputer } from '@tsynapse/api';
import { Button, Card, confirm, Reveal, Section } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { XStack } from 'tamagui';

import { useNow } from '@/time/use-now';

import { useForgetPrograms } from '../programs-queries';
import { sourceText } from './set-up-words';

type SourceChoiceProps = {
  readonly sources: readonly RememberedComputer[];
  readonly chosen: RememberedComputer;
  readonly onChoose: (deviceId: string) => void;
};

export function SourceChoice({ sources, chosen, onChoose }: SourceChoiceProps) {
  const now = useNow();
  const forget = useForgetPrograms();
  const askToForget = async () => {
    const agreed = await confirm({
      title: `Forget the programs of ${chosen.name}?`,
      message: 'The computer is gone, so the hub cannot read this list again.',
      confirmLabel: 'Forget',
      icon: 'delete',
      destroys: true,
    });
    if (agreed) forget.mutate(chosen.deviceId);
  };
  return (
    <Section label="Like which computer">
      <Card p="$2">
        <ChoiceList
          label="Like which computer"
          choices={sources.map((source) => ({
            value: source.deviceId,
            label: source.name,
            explanation: sourceText(source, now),
          }))}
          selected={chosen.deviceId}
          onSelect={onChoose}
        />
      </Card>
      <Reveal open={chosen.gone === true} inGap="$2">
        <XStack>
          <Button look="outline" busy={forget.isPending} onPress={() => void askToForget()}>
            {`Forget the list of ${chosen.name}`}
          </Button>
        </XStack>
      </Reveal>
    </Section>
  );
}
