import { Group, SwitchRow } from '@tsynapse/ui';

import type { ServiceSectionProps } from './permission-sections';
import { Hint } from './service-rows';

export function AnswersSwitch({ services, state, onChanged }: ServiceSectionProps) {
  const { takesAnswersFromElsewhere } = state;
  return (
    <>
      <Group>
        <SwitchRow
          label="Answer from other devices"
          value={takesAnswersFromElsewhere}
          onChange={(on) => {
            services.takeAnswersFromElsewhere(on);
            onChanged();
          }}
        />
      </Group>
      <Hint>
        {takesAnswersFromElsewhere
          ? 'From the next notification on, your other devices can answer a message and press its buttons. This phone does it, in your name.'
          : 'Your other devices can read the messages of this phone, but not answer them.'}
      </Hint>
    </>
  );
}
