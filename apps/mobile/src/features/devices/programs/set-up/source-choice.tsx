import { t } from '@lingui/core/macro';
import { Button, Card, confirm, Reveal, Section } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { XStack } from 'tamagui';

import { useNow } from '@/time/use-now';

import { useForgetPrograms } from '../programs-queries';
import type { Source } from './set-up-plan';
import { sourceText } from './set-up-words';

type SourceChoiceProps = {
  readonly sources: readonly Source[];
  readonly chosen: Source;
  readonly onChoose: (deviceId: string) => void;
};

export function SourceChoice({ sources, chosen, onChoose }: SourceChoiceProps) {
  const now = useNow();
  const forget = useForgetPrograms();
  const askToForget = async () => {
    const agreed = await confirm({
      title: t`Forget the programs of ${{ name: chosen.name }}?`,
      message: t`The computer was removed, so the hub cannot read this list again.`,
      confirmLabel: t`Forget`,
      icon: 'delete',
      because: 'lost',
    });
    if (agreed) forget.mutate(chosen.deviceId);
  };
  return (
    <Section label={t`Like which computer`}>
      <Card p="$2">
        <ChoiceList
          label={t`Like which computer`}
          choices={sources.map((source) => ({
            value: source.deviceId,
            label: source.name,
            explanation: source.remembered
              ? sourceText(source.remembered, now)
              : t`Without its programs, because the hub knows none that fit this system.`,
          }))}
          selected={chosen.deviceId}
          onSelect={onChoose}
        />
      </Card>
      <Reveal open={chosen.remembered?.gone === true} inGap="$2">
        <XStack>
          <Button look="outline" busy={forget.isPending} onPress={() => void askToForget()}>
            {t`Forget the list of ${{ name: chosen.name }}`}
          </Button>
        </XStack>
      </Reveal>
    </Section>
  );
}
