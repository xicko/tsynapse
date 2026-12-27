import { t } from '@lingui/core/macro';
import { ChoiceGroup, SmoothHeight, Swap } from '@tsynapse/ui';
import { MomentField } from '@tsynapse/ui/dates/moment-field';
import { YStack } from 'tamagui';

import { ScheduleFields } from '../jobs/schedule/schedule-fields';
import { TimeZoneField } from '../jobs/time-zone-field';

import { EndFields } from './end-fields';
import type { LaterDraft, LaterField, LaterProblems } from './later-draft';
import { momentText, quickTimes, type Moment } from './moments';

type WhenFieldsProps = {
  readonly draft: LaterDraft;
  readonly now: number;
  readonly reset: Date | undefined;
  readonly problems: LaterProblems;
  readonly onChange: (part: Partial<LaterDraft>, ...fields: readonly LaterField[]) => void;
};

function PickedTime({ draft, now, problems, onChange }: Omit<WhenFieldsProps, 'reset'>) {
  const { day, clock } = draft;
  return (
    <MomentField
      label={t`Day and time`}
      earliest={momentText(now)}
      error={problems.clock}
      value={day && clock ? `${day}T${clock}` : undefined}
      onChange={(moment = '') =>
        onChange({ day: moment.slice(0, 10), clock: moment.slice(11) }, 'clock')
      }
    />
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
        label={t`When`}
        choices={[
          ...quickTimes(now, reset),
          { value: 'pick', label: t`Pick a time` },
          { value: 'repeat', label: t`Repeat` },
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
