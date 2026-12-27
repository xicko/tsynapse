import { t } from '@lingui/core/macro';
import { Text, TextField } from '@tsynapse/ui';
import { DateField } from '@tsynapse/ui/dates/date-field';

import { CommandFields } from './command-fields';
import { fieldLabels, type JobDraft, type JobProblems } from './job-draft';

type KindFieldsProps = {
  readonly draft: JobDraft;
  readonly problems: JobProblems;
  readonly computerIsGiven: boolean;
  readonly isNew: boolean;
  readonly onChange: (part: Partial<JobDraft>, ...fields: readonly (keyof JobProblems)[]) => void;
};

function exampleOfDays({ message, since }: Pick<JobDraft, 'message' | 'since'>): string {
  const [words, day] = [message.trim(), since.trim()];
  if (words) return t`Sends “12 ${words}”.`;
  return day ? t`Sends “12 days since ${day}”.` : t`Sends “12 days since the date”.`;
}

export function KindFields(props: KindFieldsProps) {
  const { draft, problems, onChange } = props;
  switch (draft.kind) {
    case 'reminder':
      return (
        <TextField
          label={fieldLabels['parameters.message']}
          placeholder={t`Stretch your legs`}
          hint={t`Sent to your devices at every run.`}
          error={problems['parameters.message']}
          value={draft.message}
          onChangeText={(message) => onChange({ message }, 'parameters.message')}
          maxLength={500}
        />
      );
    case 'day_count':
      return (
        <>
          <DateField
            label={fieldLabels['parameters.since']}
            error={problems['parameters.since']}
            value={draft.since || undefined}
            onChange={(since = '') => onChange({ since }, 'parameters.since')}
          />
          <TextField
            label={t`Text after the number (optional)`}
            placeholder={t`days without coffee`}
            hint={exampleOfDays(draft)}
            error={problems['parameters.message']}
            value={draft.message}
            onChangeText={(message) => onChange({ message }, 'parameters.message')}
            maxLength={500}
          />
        </>
      );
    case 'health_check':
      return (
        <TextField
          label={fieldLabels['parameters.url']}
          placeholder="https://example.com/health"
          hint={t`Sends a message when it stops answering, and when it answers again.`}
          error={problems['parameters.url']}
          value={draft.url}
          onChangeText={(url) => onChange({ url }, 'parameters.url')}
          inputMode="url"
          maxLength={2000}
          autoCorrect={false}
          autoCapitalize="none"
        />
      );
    case 'agent_prompt':
      return (
        <Text color="$textMuted">{t`Choose the time on the next page, with the calendar button.`}</Text>
      );
    case 'command':
      return <CommandFields {...props} />;
  }
}
