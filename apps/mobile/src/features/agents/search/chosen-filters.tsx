import { t } from '@lingui/core/macro';
import { Reveal } from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { momentSpanWords } from '@tsynapse/ui/dates/moment-span-field';
import { XStack } from 'tamagui';

import { dayAgo } from '@/features/notifications/time-range';
import { useToday } from '@/time/use-now';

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

export function ChosenFilters({ filter, onFilter }: ChosenProps) {
  const narrowed = isNarrowed(filter);
  return (
    <Reveal open={narrowed}>
      {narrowed ? <Chosen filter={filter} onFilter={onFilter} /> : null}
    </Reveal>
  );
}
