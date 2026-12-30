import { t } from '@lingui/core/macro';
import { Trash2 } from '@tamagui/lucide-icons';
import { Button, confirm, IconButton, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, YStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PlainText } from '@/components/plain-text-view';
import { ownerAgrees } from '@/lock/authenticate';
import { GroupedList } from '@/queries/grouped-list';
import { sentence } from '@/sentences/sentence';
import { useNow } from '@/time/use-now';

import { whoIsOlder } from '../changes/change-queries';
import { useComputers } from '../use-computers';

import {
  isOfWorkers,
  useAllowedCommands,
  useAskAgain,
  useTurnOn,
  type Allowed,
} from './always-queries';
import { placeOf, usesOf, usesOfWorkers, workersOf } from './always-words';

type Words = {
  readonly name: string;
  readonly place: string;
  readonly uses: string;
};

type RowProps = {
  readonly rule: Allowed;
  readonly computer: string;
  readonly now: number;
};

function wordsOf({ rule, computer, now }: RowProps): Words {
  return isOfWorkers(rule)
    ? { name: workersOf(rule), place: computer, uses: usesOfWorkers(rule, now) }
    : { name: rule.line, place: placeOf(rule, computer), uses: usesOf(rule, now) };
}

type TurnOnProps = Omit<RowProps, 'now'> & Pick<Words, 'name' | 'place'>;

function TurnOn({ rule, computer, name, place }: TurnOnProps) {
  const { mutate, isPending } = useTurnOn(rule.id, name);
  const refusal = useComputers().get(rule.nodeId)?.trust?.refusal;
  const turnOn = async () => {
    const agreed = await confirm({
      title: t`Always allow this on ${computer} again?`,
      message: [name, place].join('\n\n'),
      confirmLabel: t`Allow`,
      icon: 'agree',
      because: 'access',
    });
    if (agreed && (await ownerAgrees(t`Always allow ${name} on ${computer}`))) mutate();
  };
  if (refusal) {
    return (
      <Text fontSize="$2" color="$textMuted">
        {sentence(refusal)}
      </Text>
    );
  }
  return (
    <Button
      self="flex-start"
      busy={isPending}
      aria-label={t`Turn on ${{ line: name }}`}
      onPress={() => void turnOn()}
    >
      {t`Turn on`}
    </Button>
  );
}

function AllowedRow({ rule, computer, now }: RowProps) {
  const { mutate, isPending } = useAskAgain(rule.id);
  const { name, place, uses } = wordsOf({ rule, computer, now });
  return (
    <LinedRow gap="$2" pr="$2" py="$2">
      <YStack flex={1} minW={0} gap="$1">
        <PlainText code={!isOfWorkers(rule)} fontSize="$3">
          {name}
        </PlainText>
        <PlainText fontSize="$2" color="$textMuted">
          {place}
        </PlainText>
        <Text fontSize="$2" color="$textMuted">
          {uses}
        </Text>
        {rule.off ? <TurnOn rule={rule} computer={computer} name={name} place={place} /> : null}
      </YStack>
      <IconButton
        label={rule.off ? t`Remove ${{ line: name }}` : t`Ask again about ${{ line: name }}`}
        icon={Trash2}
        busy={isPending}
        disabled={isPending}
        onPress={() => mutate()}
      />
    </LinedRow>
  );
}

function groupsOf(rules: readonly Allowed[]) {
  const workers = rules.filter(isOfWorkers);
  const commands = rules.filter((rule) => !isOfWorkers(rule));
  if (workers.length === 0) return [{ items: commands }];
  return [
    { label: t`Commands`, items: commands },
    { label: t`Workers on other computers`, items: workers },
  ];
}

export function AllowedCommandsScreen() {
  const query = useAllowedCommands();
  const { nameOf } = useComputers();
  const now = useNow();
  if (whoIsOlder(query.error)) return <NeedsUpdate />;
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={query}
        loading={t`Loading what is always allowed…`}
        shape={<SkeletonGroup rows={3} end={20} />}
        failed={t`Could not load what is always allowed`}
        empty={{
          title: t`Agents always ask`,
          message: t`On your phone, choose “Always…” for a command, or allow workers on another computer.`,
          isPlain: true,
        }}
        groupsOf={groupsOf}
        keyOf={({ id }) => id}
        renderItem={(rule) => <AllowedRow rule={rule} computer={nameOf(rule.nodeId)} now={now} />}
      />
    </View>
  );
}
