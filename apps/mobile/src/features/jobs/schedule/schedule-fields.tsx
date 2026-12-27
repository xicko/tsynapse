import { plural, t } from '@lingui/core/macro';
import { ChoiceGroup, MultiChoiceGroup, SmoothHeight, Swap, TextField } from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { YStack } from 'tamagui';

import {
  hourSteps,
  minuteSteps,
  scheduleChoices,
  toExpression,
  weekdays,
  type ScheduleChoice,
  type ScheduleDraft,
  type ScheduleField,
} from './schedule';

const hourChoices = hourSteps.map((step) => ({
  value: step,
  label: plural(step, { 1: 'Every hour', one: '# hour', other: '# hours' }),
}));

const minuteChoices = minuteSteps.map((step) => ({
  value: step,
  label: plural(step, { 1: 'Every minute', one: '# minute', other: '# minutes' }),
}));

type ScheduleFieldsProps = {
  readonly schedule: ScheduleDraft;
  readonly problems: Partial<Record<ScheduleField, string>>;
  readonly onChange: (schedule: ScheduleDraft, changed: readonly ScheduleField[]) => void;
};

function withChoice(schedule: ScheduleDraft, choice: ScheduleChoice): ScheduleDraft {
  const result = toExpression(schedule);
  const expression = 'expression' in result ? result.expression : schedule.expression;
  return { ...schedule, choice, expression };
}

export function ScheduleFields({ schedule, problems, onChange }: ScheduleFieldsProps) {
  const { choice, time, days, dayOfMonth, everyHours, minute, everyMinutes, expression } = schedule;
  const change = (field: ScheduleField, part: Partial<ScheduleDraft>) =>
    onChange({ ...schedule, ...part }, [field, 'schedule']);
  const hasTime = ['daily', 'weekdays', 'weekly', 'monthly'].includes(choice);

  return (
    <YStack gap="$4">
      <ChoiceGroup
        label={t`Schedule`}
        choices={scheduleChoices}
        selected={choice}
        error={choice === 'custom' ? undefined : problems.schedule}
        onSelect={(value) =>
          onChange(withChoice(schedule, value), [
            'time',
            'days',
            'dayOfMonth',
            'minute',
            'schedule',
          ])
        }
      />
      <SmoothHeight>
        <Swap at={choice}>
          <YStack gap="$4">
            {choice === 'weekly' ? (
              <MultiChoiceGroup
                label={t`Days`}
                choices={weekdays}
                selected={days}
                error={problems.days}
                onChange={(values) => change('days', { days: values })}
              />
            ) : null}
            {choice === 'monthly' ? (
              <TextField
                label={t`Day of the month`}
                hint={t`Months without this day are skipped.`}
                error={problems.dayOfMonth}
                value={dayOfMonth}
                onChangeText={(text) => change('dayOfMonth', { dayOfMonth: text })}
                inputMode="numeric"
                maxLength={2}
              />
            ) : null}
            {hasTime ? (
              <TimeField
                label={t`Time`}
                error={problems.time}
                value={time || undefined}
                onChange={(next = '') => change('time', { time: next })}
              />
            ) : null}
            {choice === 'hourly' ? (
              <>
                <ChoiceGroup
                  label={t`How often`}
                  choices={hourChoices}
                  selected={everyHours}
                  onSelect={(value) => change('schedule', { everyHours: value })}
                />
                <TextField
                  label={t`Minute of the hour`}
                  error={problems.minute}
                  value={minute}
                  onChangeText={(text) => change('minute', { minute: text })}
                  inputMode="numeric"
                  maxLength={2}
                />
              </>
            ) : null}
            {choice === 'minutes' ? (
              <ChoiceGroup
                label={t`How often`}
                choices={minuteChoices}
                selected={everyMinutes}
                onSelect={(value) => change('schedule', { everyMinutes: value })}
              />
            ) : null}
            {choice === 'custom' ? (
              <TextField
                label={t`Cron expression`}
                placeholder="0 9 * * 1-5"
                hint={t`Minute, hour, day of the month, month, day of the week.`}
                error={problems.schedule}
                value={expression}
                onChangeText={(text) => change('schedule', { expression: text })}
                maxLength={100}
                autoCorrect={false}
                autoCapitalize="none"
              />
            ) : null}
          </YStack>
        </Swap>
      </SmoothHeight>
    </YStack>
  );
}
