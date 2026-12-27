import { Bot, X } from '@tamagui/lucide-icons';
import type { AgentApproval } from '@tsynapse/api';
import { focusRing, reachable, Reveal, scale, Spoken, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View, XStack } from 'tamagui';

import { useNews } from '@/events/use-news';
import { useTellMissing } from '@/queries/missing-parts';

import { allRequestsHref } from '../agent-routes';
import { openApproval } from '../open-agent';

import { useWaitingApprovals } from './approval-queries';
import { kindOf } from './asked-kind';
import { useLookedAtStore } from './looked-at-store';
import { useNewRequests } from './new-requests';

const pressable = {
  ...reachable,
  tag: 'button',
  role: 'button',
  minH: scale.size[8],
  borderWidth: 0,
  bg: 'transparent',
  items: 'center',
  cursor: 'pointer',
  pressStyle: { bg: '$accentBorder' },
  focusVisibleStyle: focusRing,
} as const;

function textOf(request: AgentApproval): string {
  switch (kindOf(request)) {
    case 'question':
      return 'An agent asks you something';
    case 'plan':
      return 'An agent has a plan for you to read';
    case 'permission':
      return `An agent waits for your answer: ${request.tool}`;
  }
}

function textFor(requests: readonly AgentApproval[]): string {
  const [first] = requests;
  if (first && requests.length === 1) return textOf(first);
  return `${requests.length} agents wait for your answer`;
}

export function RequestLine() {
  const requests = useNewRequests();
  useTellMissing(useWaitingApprovals(), 'requests of agents');
  const look = useLookedAtStore((state) => state.look);
  const text = textFor(requests);
  const isNews = useNews('requests', requests.map(({ id }) => id).join(' '));
  const hide = () => look(requests.map(({ id }) => id));
  const review = () => {
    const [first] = requests;
    if (first && requests.length === 1) openApproval(first.id);
    else router.navigate(allRequestsHref);
  };
  return (
    <Reveal open={requests.length > 0}>
      <XStack mb="$2" bg="$accentSurface">
        <Spoken role="status" aria-live={isNews ? 'polite' : 'off'} flex={1}>
          <XStack
            {...pressable}
            aria-label={`${text}. Review`}
            gap="$2"
            pl="$4"
            pr="$2"
            onPress={review}
          >
            <Bot size="$icon.standard" color="$accentText" />
            <Text shrink={1} fontSize="$2" fontWeight="600" color="$accentText" numberOfLines={2}>
              {text}
            </Text>
          </XStack>
        </Spoken>
        <View {...pressable} aria-label="Hide" width="$8" justify="center" onPress={hide}>
          <X size="$icon.standard" color="$accentText" />
        </View>
      </XStack>
    </Reveal>
  );
}
