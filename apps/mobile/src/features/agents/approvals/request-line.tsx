import { Bot, X } from '@tamagui/lucide-icons';
import type { AgentApproval } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';
import { Text, View, XStack } from 'tamagui';

import { useTellMissing } from '@/queries/missing-parts';

import { allRequestsHref } from '../agent-routes';
import { openApproval } from '../open-agent';

import { useWaitingApprovals } from './approval-queries';
import { kindOf } from './asked-kind';
import { useLookedAtStore } from './looked-at-store';
import { useNewRequests } from './new-requests';

const pressable = {
  ...(Platform.OS === 'web' ? {} : { accessible: true }),
  tag: 'button',
  role: 'button',
  minH: 44,
  borderWidth: 0,
  bg: 'transparent',
  items: 'center',
  cursor: 'pointer',
  pressStyle: { bg: '$accentBorder' },
  focusVisibleStyle: {
    outlineColor: '$outlineColor',
    outlineStyle: 'solid',
    outlineWidth: 2,
    outlineOffset: -2,
  },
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
  const hide = () => look(requests.map(({ id }) => id));
  const review = () => {
    const [first] = requests;
    if (first && requests.length === 1) openApproval(first.id);
    else router.navigate(allRequestsHref);
  };
  return (
    <Reveal open={requests.length > 0}>
      <XStack mb="$2" bg="$accentSurface">
        <XStack
          {...pressable}
          aria-label={`${text}. Review`}
          aria-live="polite"
          flex={1}
          gap="$2"
          pl="$4"
          pr="$2"
          onPress={review}
        >
          <Bot size={16} color="$accentText" />
          <Text shrink={1} fontSize="$2" fontWeight="600" color="$accentText" numberOfLines={2}>
            {text}
          </Text>
        </XStack>
        <View {...pressable} aria-label="Hide" width={44} justify="center" onPress={hide}>
          <X size={16} color="$accentText" />
        </View>
      </XStack>
    </Reveal>
  );
}
