import { t } from '@lingui/core/macro';
import { Bot, ChevronRight } from '@tamagui/lucide-icons';
import type { AgentHelper } from '@tsynapse/api';
import { Button, FadeIn, Reveal, scale, StateRing } from '@tsynapse/ui';
import { memo, useState } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { openHelper } from '../open-agent';
import { TitleLine, titleParts } from '../sessions/steps/step-title';
import type { HelperStart } from '../sessions/timeline-rows';

import { endingOf, helperName, kindOfHelper, signOf, titleOfNewest } from './helper-words';
import { WorkOf } from './time-taken';

const lineHeight = scale.lineHeight[2];

function needsItsLine(helper: AgentHelper | undefined): helper is AgentHelper {
  return helper !== undefined && (helper.state === 'working' || Boolean(helper.reason));
}

function Doing({ helper }: { readonly helper: AgentHelper }) {
  const { state, newest } = helper;
  const parts =
    state === 'working' && newest
      ? titleParts(titleOfNewest(newest))
      : [{ text: revealHidden(endingOf(helper) ?? t`Begins`), look: state }];
  return (
    <XStack height={lineHeight} items="center" gap="$2">
      <TitleLine small parts={parts} />
      <WorkOf helper={helper} />
    </XStack>
  );
}

type HelperRowProps = {
  readonly sessionId: string;
  readonly start: HelperStart;
  readonly helper: AgentHelper | undefined;
};

export const HelperRow = memo(function HelperRow({ sessionId, start, helper }: HelperRowProps) {
  const named = helper ?? { description: start.about ?? '' };
  const ending = helper ? (endingOf(helper) ?? t`Works`) : '';
  const isOpen = needsItsLine(helper);
  const [wasOpen, setWasOpen] = useState(isOpen);
  if (isOpen && !wasOpen) setWasOpen(true);
  const title = [
    { text: `${revealHidden(kindOfHelper(named))} ` },
    { text: revealHidden(named.description ?? ''), look: 'about' },
  ];
  return (
    <Button
      look="ghost"
      height="auto"
      minH="$true"
      mx="$-2"
      px="$2"
      py="$2"
      justify="flex-start"
      aria-label={revealHidden([helperName(named), ending].filter(Boolean).join('. '))}
      onPress={() => openHelper(sessionId, start.helperId)}
    >
      <XStack flex={1} minW={0} items="center" gap="$2">
        <View width="$4">{helper ? <StateRing state={signOf(helper)} cools /> : null}</View>
        <YStack flex={1} minW={0}>
          <XStack height={lineHeight} items="center" gap="$2">
            <Bot size="$icon.standard" color="$textMuted" />
            <TitleLine key={helper ? 'known' : 'asked for'} parts={title} />
            {helper && !isOpen ? (
              <FadeIn still={!wasOpen}>
                <WorkOf helper={helper} />
              </FadeIn>
            ) : null}
          </XStack>
          <Reveal open={isOpen}>{isOpen ? <Doing helper={helper} /> : null}</Reveal>
        </YStack>
        <ChevronRight size="$icon.standard" color="$textMuted" />
      </XStack>
    </Button>
  );
});
