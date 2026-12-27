import { Group, SwitchRow } from '@tsynapse/ui';

import type { ServiceSectionProps } from './permission-sections';
import { Hint } from './service-rows';

export function AnswersSwitch({ services, state, onChanged }: ServiceSectionProps) {
  const { takesAnswersFromElsewhere } = state;
  return (
    <>
      <Group>
        <SwitchRow
          label="Answer elsewhere"
          icon="answers"
          value={takesAnswersFromElsewhere}
          onChange={(on) => {
            services.takeAnswersFromElsewhere(on);
            onChanged();
          }}
        />
      </Group>
      <Hint>
        {takesAnswersFromElsewhere
          ? 'Other devices can answer and press buttons in your name.'
          : 'Your other devices can read messages, but not answer.'}
      </Hint>
    </>
  );
}
