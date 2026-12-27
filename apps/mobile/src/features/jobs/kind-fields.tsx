import { TextField } from '@tsynapse/ui';
import { DateField } from '@tsynapse/ui/dates/date-field';
import { Text } from 'tamagui';

import { CommandFields } from './command-fields';
import { fieldLabels, type JobDraft, type JobProblems } from './job-draft';

type KindFieldsProps = {
  readonly draft: JobDraft;
  readonly problems: JobProblems;
  readonly computerIsGiven: boolean;
  readonly onChange: (part: Partial<JobDraft>, ...fields: readonly (keyof JobProblems)[]) => void;
};

export function KindFields(props: KindFieldsProps) {
  const { draft, problems, onChange } = props;
  switch (draft.kind) {
    case 'reminder':
      return (
        <TextField
          label={fieldLabels['parameters.message']}
          placeholder="Stretch your legs"
          hint="Sent to your devices at every run."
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
            label="Text after the number (optional)"
            placeholder="days without coffee"
            hint={`Sends “12 ${draft.message.trim() || `days since ${draft.since.trim() || 'the date'}`}”.`}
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
          hint="Sends a message when it stops answering, and when it answers again."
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
        <Text color="$textMuted">
          Choose the computer, the folder and the agent on the next page. The button with the
          calendar there plans it for later.
        </Text>
      );
    case 'command':
      return <CommandFields {...props} />;
  }
}
