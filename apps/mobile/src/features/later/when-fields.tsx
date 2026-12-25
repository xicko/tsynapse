import { ChoiceGroup, SmoothHeight, Swap, TextField } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { formatClock, parseClock } from '../jobs/schedule/clock-time';
import { ScheduleFields } from '../jobs/schedule/schedule-fields';
import { TimeZoneField } from '../jobs/time-zone-field';

import { EndFields } from './end-fields';
import type { LaterDraft, LaterField, LaterProblems } from './later-draft';
import { coming, quickTimes, type Moment } from './moments';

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
  return (
    <YStack gap="$4">
      <ChoiceGroup
        label="Day"
        choices={isListed ? days : [...days, { value: draft.day, label: draft.day }]}
        selected={draft.day}
        onSelect={(day) => onChange({ day }, 'clock')}
      />
      <TextField
        label="Time"
        placeholder="23:30"
        hint="24 hours, such as 07:30 or 1930."
        error={problems.clock}
        value={draft.clock}
        onChangeText={(clock) => onChange({ clock }, 'clock')}
        onBlur={() => {
          const time = parseClock(draft.clock);
          if (time) onChange({ clock: formatClock(time) });
        }}
        maxLength={8}
        autoCorrect={false}
        autoCapitalize="none"
      />
    </YStack>
  );
}

function Repeated({ draft, problems, onChange }: Omit<WhenFieldsProps, 'reset' | 'now'>) {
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
      <EndFields draft={draft} problems={problems} onChange={onChange} />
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
          {moment === 'repeat' ? <Repeated {...parts} /> : null}
        </Swap>
      </SmoothHeight>
    </>
  );
}
