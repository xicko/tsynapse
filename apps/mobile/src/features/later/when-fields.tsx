import { ChoiceGroup, Reveal, SmoothHeight, Swap } from '@tsynapse/ui';
import { DateField } from '@tsynapse/ui/dates/date-field';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { ScheduleFields } from '../jobs/schedule/schedule-fields';
import { TimeZoneField } from '../jobs/time-zone-field';

import { EndFields } from './end-fields';
import type { LaterDraft, LaterField, LaterProblems } from './later-draft';
import { coming, quickTimes, type Moment } from './moments';

const other = 'other';

type WhenFieldsProps = {
  readonly draft: LaterDraft;
  readonly now: number;
  readonly reset: Date | undefined;
  readonly problems: LaterProblems;
  readonly onChange: (part: Partial<LaterDraft>, ...fields: readonly LaterField[]) => void;
};

function PickedTime({ draft, now, problems, onChange }: Omit<WhenFieldsProps, 'reset'>) {
  const days = coming(now);
  const isListed = days.some(({ value }) => value === draft.day);
  const [choosesOther, setChoosesOther] = useState(!isListed);
  const isOther = choosesOther || !isListed;
  return (
    <YStack gap="$4">
      <YStack gap="$3">
        <ChoiceGroup
          label="Day"
          choices={[...days, { value: other, label: 'Another day' }]}
          selected={isOther ? other : draft.day}
          onSelect={(day) => {
            setChoosesOther(day === other);
            if (day !== other) onChange({ day }, 'clock');
          }}
        />
        <Reveal open={isOther} inGap="$3">
          <DateField
            label="Which day"
            earliest={days[0]?.value}
            value={draft.day || undefined}
            onChange={(day = '') => onChange({ day }, 'clock')}
          />
        </Reveal>
      </YStack>
      <TimeField
        label="Time"
        error={problems.clock}
        value={draft.clock || undefined}
        onChange={(clock = '') => onChange({ clock }, 'clock')}
      />
    </YStack>
  );
}

function Repeated({ draft, now, problems, onChange }: Omit<WhenFieldsProps, 'reset'>) {
  return (
    <YStack gap="$4">
      <ScheduleFields
        schedule={draft.schedule}
        problems={problems}
        onChange={(schedule, fields) => onChange({ schedule }, ...fields)}
      />
      <TimeZoneField
        value={draft.timeZone}
        error={problems.timeZone}
        onChange={(timeZone) => onChange({ timeZone }, 'timeZone')}
      />
      <EndFields now={now} draft={draft} problems={problems} onChange={onChange} />
    </YStack>
  );
}

export function WhenFields({ draft, now, reset, problems, onChange }: WhenFieldsProps) {
  const { moment } = draft;
  const parts = { draft, problems, onChange };
  const isOwn = moment === 'pick' || moment === 'repeat';
  return (
    <>
      <ChoiceGroup<Moment>
        label="When"
        choices={[
          ...quickTimes(now, reset),
          { value: 'pick', label: 'Pick a time' },
          { value: 'repeat', label: 'Repeat' },
        ]}
        selected={moment}
        error={isOwn ? undefined : problems.clock}
        onSelect={(value) => onChange({ moment: value }, 'clock', 'schedule', 'time')}
      />
      <SmoothHeight>
        <Swap at={isOwn ? moment : 'quick'}>
          {moment === 'pick' ? <PickedTime {...parts} now={now} /> : null}
          {moment === 'repeat' ? <Repeated {...parts} now={now} /> : null}
        </Swap>
      </SmoothHeight>
    </>
  );
}
