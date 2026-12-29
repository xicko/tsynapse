import { t } from '@lingui/core/macro';
import { Group, Reveal, Row, Section } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { Steps } from '@/features/remote/steps';
import { useHub } from '@/hub/hub-session';

import { Hint } from './service-rows';

const steps = [
  t`In the Shortcuts app, open Automation and add one for Message.`,
  t`Under Message Contains, type one space, so that every message counts.`,
  t`Turn off Ask Before Running. Since iOS 27, also allow it while the iPhone is locked.`,
  t`Add the action Get Contents of URL and paste the address from below.`,
  t`Press Show More. Choose POST, then JSON, and add a text field named text.`,
  t`As its value choose Shortcut Input.`,
  t`To try it, send this iPhone the message “Your code is 482913”.`,
];

export function IphoneCodes() {
  const { hubUrl } = useHub();
  const [showsSteps, setShowsSteps] = useState(false);
  return (
    <Section label={t`One-time codes`}>
      <YStack gap="$2">
        <Group>
          <Row
            title={t`Send codes of this iPhone`}
            detail={t`Your other devices get them at once`}
            icon="codes"
            expanded={showsSteps}
            onPress={() => setShowsSteps(!showsSteps)}
          />
        </Group>
        <Reveal open={showsSteps} inGap="$2">
          <YStack gap="$3">
            <Steps
              title={t`How to set it up`}
              steps={steps}
              command={`${hubUrl}/api/v1/text-messages`}
            />
            <Hint>{t`Tailscale has to stay connected on this iPhone.`}</Hint>
            <Hint>{t`The hub keeps only messages with a code.`}</Hint>
          </YStack>
        </Reveal>
      </YStack>
    </Section>
  );
}
