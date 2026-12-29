import { t } from '@lingui/core/macro';
import { Filter } from '@tamagui/lucide-icons';
import { IconButton, Reveal, SearchField } from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { momentSpanWords } from '@tsynapse/ui/dates/moment-span-field';
import { XStack, YStack } from 'tamagui';

import { dayAgo } from '@/features/notifications/time-range';
import { openSheet } from '@/sheets/open-sheet';
import { useToday } from '@/time/use-now';

import { AskButton } from '../questions/ask-box';

import { useFilterChoices } from './filter-choices';
import { hasTime, isNarrowed, type SessionFilter } from './session-filter';

type ChosenProps = {
  readonly filter: SessionFilter;
  readonly onFilter: (filter: SessionFilter) => void;
};

function Chosen({ filter, onFilter }: ChosenProps) {
  const { projects, agents, computers } = useFilterChoices(filter);
  const today = useToday();
  const { projectId, provider, nodeId, time } = filter;
  const labelIn = (choices: typeof projects, chosen: string | undefined) =>
    choices.find(({ value }) => value === chosen)?.label;
  const chips = [
    { label: labelIn(projects, projectId), without: { projectId: undefined } },
    { label: labelIn(agents, provider), without: { provider: undefined } },
    { label: labelIn(computers, nodeId), without: { nodeId: undefined } },
    {
      label: hasTime(filter) ? momentSpanWords(time, dayAgo(today, 0)) : undefined,
      without: { time: {} },
    },
  ];
  return (
    <XStack gap="$2" pt="$2" flexWrap="wrap">
      {chips.map(({ label, without }) =>
        label ? (
          <Chip
            key={Object.keys(without).join()}
            label={label}
            name={t`Remove filter ${label}`}
            onRemove={() => onFilter({ ...filter, ...without })}
          />
        ) : null,
      )}
    </XStack>
  );
}

type SearchBarProps = ChosenProps & {
  readonly typed: string;
  readonly onType: (text: string) => void;
};

export function SearchBar({ typed, filter, onType, onFilter }: SearchBarProps) {
  const narrowed = isNarrowed(filter);
  const chooseFilter = async () => {
    const chosen = await openSheet('session-filter-sheet', { filter });
    if (chosen) onFilter(chosen);
  };
  return (
    <YStack>
      <XStack gap="$2">
        <SearchField label={t`Search agents`} value={typed} onChange={onType} />
        <IconButton
          label={t`Filter`}
          icon={Filter}
          look="secondary"
          onPress={() => void chooseFilter()}
        />
        <AskButton />
      </XStack>
      <Reveal open={narrowed}>
        {narrowed ? <Chosen filter={filter} onFilter={onFilter} /> : null}
      </Reveal>
    </YStack>
  );
}
