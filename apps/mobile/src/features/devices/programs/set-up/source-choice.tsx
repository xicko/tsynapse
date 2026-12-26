import type { RememberedComputer } from '@tsynapse/api';
import { Button, Card, confirm, Reveal, Section } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { ChoiceRow } from '@/features/agents/start/choice-row';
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
      destroys: true,
    });
    if (agreed) forget.mutate(chosen.deviceId);
  };
  return (
    <Section label="Like which computer">
      <Card p="$2">
        <YStack role="radiogroup" aria-label="Like which computer">
          {sources.map((source) => (
            <ChoiceRow
              key={source.deviceId}
              kind="radio"
              label={source.name}
              explanation={sourceText(source, now)}
              chosen={source === chosen}
              onPress={() => onChoose(source.deviceId)}
            />
          ))}
        </YStack>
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
