import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Button, motion } from '@tsynapse/ui';
import { Keys } from '@tsynapse/ui/show/keys';
import { useEffect, useEffectEvent } from 'react';
import { Platform } from 'react-native';
import Animated, { FadeIn, FadeOut } from 'react-native-reanimated';

import { PageColumn } from '@/components/page-column';
import { useHasSidebar } from '@/navigation/layout-store';

import { useIsCramped } from '../room/room-to-read';
import { keepsFocus } from '../suggestions/keeps-focus';

import { useOffer } from './next-message-area';
import { useNextMessage } from './use-next-message';

const hasKeys = Platform.OS === 'web';
const entering = FadeIn.duration(motion.standard);
const exiting = FadeOut.duration(motion.quick);

type NextMessageProps = { readonly session: AgentSession; readonly isAtEnd: boolean };

export function NextMessage({ session, isAtEnd }: NextMessageProps) {
  const { next, take } = useNextMessage(session);
  const offer = useOffer();
  const isCramped = useIsCramped();
  const isWide = useHasSidebar();
  const isShown = next !== undefined && isAtEnd && !isCramped;
  const takesTab = hasKeys && isWide && isShown;
  const taken = useEffectEvent(take);

  useEffect(() => (takesTab ? offer.stand(() => taken()) : undefined), [offer, takesTab]);

  const press = () => {
    take();
    if (hasKeys) offer.focusField();
  };

  return (
    <PageColumn kind="text" position="absolute" b="$3" items="flex-start" pointerEvents="box-none">
      {isShown ? (
        <Animated.View entering={entering} exiting={exiting}>
          <Button
            look="outline"
            bg="$surface"
            py="$2"
            aria-label={t`Write the suggested message: ${next}`}
            {...(takesTab ? { 'aria-keyshortcuts': 'Tab' } : {})}
            textProps={{ text: 'left' }}
            iconAfter={takesTab ? <Keys ways={[['Tab']]} /> : undefined}
            onPress={press}
            {...keepsFocus}
          >
            {next}
          </Button>
        </Animated.View>
      ) : null}
    </PageColumn>
  );
}
