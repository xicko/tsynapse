import { Bot, Check, ChevronRight, CircleAlert, CircleStop } from '@tamagui/lucide-icons';
import type { AgentHelper } from '@tsynapse/api';
import { Button, FadeIn, Swap } from '@tsynapse/ui';
import { memo, type ReactNode } from 'react';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { openHelper } from '../open-agent';
import { TitleLine, titleParts } from '../sessions/steps/step-title';
import type { HelperStart } from '../sessions/timeline-rows';
import { revealHidden } from '../text/plain-text';

import { endingOf, helperName, kindOfHelper, titleOfNewest } from './helper-words';
import { WorkOf } from './time-taken';

const markSize = 16;
const lineHeight = 20;

export function HelperMark({ state }: { readonly state: AgentHelper['state'] }) {
  switch (state) {
    case 'working':
      return <Spinner size="small" color="$textMuted" />;
    case 'finished':
      return <Check size={markSize} color="$successText" />;
    case 'failed':
      return <CircleAlert size={markSize} color="$dangerText" />;
    case 'stopped':
      return <CircleStop size={markSize} color="$textMuted" />;
  }
}

function Ending({ helper }: { readonly helper: AgentHelper }) {
  return (
    <Text
      flex={1}
      minW={0}
      text="left"
      fontSize="$1"
      lineHeight={lineHeight}
      color={helper.state === 'failed' ? '$dangerText' : '$textMuted'}
      numberOfLines={1}
    >
      {revealHidden(endingOf(helper) ?? 'Begins')}
    </Text>
  );
}

function Doing({ helper }: { readonly helper: AgentHelper }) {
  const { state, newest } = helper;
  const title = state === 'working' && newest ? titleOfNewest(newest) : undefined;
  return (
    <View flex={1} minW={0} height={lineHeight} overflow="hidden">
      <Swap quick at={title ? `${title.word} ${title.about}` : state}>
        <XStack height={lineHeight} items="center">
          {title ? <TitleLine parts={titleParts(title)} small /> : <Ending helper={helper} />}
        </XStack>
      </Swap>
    </View>
  );
}

type SideProps = { readonly width?: number; readonly children: ReactNode };

function Side({ width = markSize, children }: SideProps) {
  return (
    <View width={width} shrink={0} items="center">
      {children}
    </View>
  );
}

type HelperRowProps = {
  readonly sessionId: string;
  readonly start: HelperStart;
  readonly helper: AgentHelper | undefined;
};

export const HelperRow = memo(function HelperRow({ sessionId, start, helper }: HelperRowProps) {
  const named = helper ?? { description: start.about ?? '' };
  const ending = helper ? (endingOf(helper) ?? 'Works') : '';
  return (
    <Button
      look="ghost"
      height="auto"
      minH={56}
      mx="$-2"
      px="$2"
      py="$1"
      justify="flex-start"
      aria-label={revealHidden([helperName(named), ending].filter(Boolean).join('. '))}
      onPress={() => openHelper(sessionId, start.helperId)}
    >
      <XStack flex={1} minW={0} items="center" gap="$2">
        <Side>
          <Bot size={markSize} color="$textMuted" />
        </Side>
        <YStack flex={1} minW={0}>
          <TitleLine
            parts={titleParts({
              word: revealHidden(kindOfHelper(named)),
              about: named.description ?? '',
              isCode: false,
            })}
          />
          <XStack height={lineHeight} items="center" gap="$2">
            {helper ? (
              <>
                <Doing helper={helper} />
                <WorkOf helper={helper} />
              </>
            ) : null}
          </XStack>
        </YStack>
        <Side width={markSize + 4}>
          {helper ? (
            <FadeIn key={helper.state} quick>
              <HelperMark state={helper.state} />
            </FadeIn>
          ) : null}
        </Side>
        <Side>
          <ChevronRight size={markSize} color="$textMuted" />
        </Side>
      </XStack>
    </Button>
  );
});
