import { ChoiceGroup, MultiChoiceGroup, SmoothHeight, Swap, TextField } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { formatClock, parseClock } from './clock-time';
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
  label: step === 1 ? 'Every hour' : `${step} hours`,
}));

const minuteChoices = minuteSteps.map((step) => ({
  value: step,
  label: step === 1 ? 'Every minute' : `${step} minutes`,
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
  const clock = parseClock(time);

  return (
    <YStack gap="$4">
      <ChoiceGroup
        label="Schedule"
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
                label="Days"
                choices={weekdays}
                selected={days}
                error={problems.days}
                onChange={(values) => change('days', { days: values })}
              />
            ) : null}
            {choice === 'monthly' ? (
              <TextField
                label="Day of the month"
                hint="Months without this day are skipped."
                error={problems.dayOfMonth}
                value={dayOfMonth}
                onChangeText={(text) => change('dayOfMonth', { dayOfMonth: text })}
                inputMode="numeric"
                maxLength={2}
              />
            ) : null}
            {hasTime ? (
              <TextField
                label="Time"
                placeholder="09:00"
                hint="24 hours, such as 07:30 or 1930."
                error={problems.time}
                value={time}
                onChangeText={(text) => change('time', { time: text })}
                onBlur={() => {
                  if (clock) onChange({ ...schedule, time: formatClock(clock) }, []);
                }}
                maxLength={8}
                autoCorrect={false}
                autoCapitalize="none"
              />
            ) : null}
            {choice === 'hourly' ? (
              <>
                <ChoiceGroup
                  label="How often"
                  choices={hourChoices}
                  selected={everyHours}
                  onSelect={(value) => change('schedule', { everyHours: value })}
                />
                <TextField
                  label="Minute of the hour"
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
                label="How often"
                choices={minuteChoices}
                selected={everyMinutes}
                onSelect={(value) => change('schedule', { everyMinutes: value })}
              />
            ) : null}
            {choice === 'custom' ? (
              <TextField
                label="Cron expression"
                placeholder="0 9 * * 1-5"
                hint="Minute, hour, day of the month, month, day of the week."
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
