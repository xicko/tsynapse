import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { ArrowLeftRight } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { View } from 'tamagui';

import { ActionLine } from '@/components/action-line';
import { showFailure } from '@/hub/show-failure';

import type { Glance } from '../glances/glance';
import { modelName, modelOf } from '../running-model';
import { useChangeSettings } from '../steering/use-change-settings';
import { useSessionProvider } from '../use-providers';

type SwitchedProps = {
  readonly sessionId: string;
  readonly from: string;
  readonly before: string;
  readonly now: string;
};

function Switched({ sessionId, from, before, now }: SwitchedProps) {
  const { mutate, isPending } = useChangeSettings(sessionId);
  const back = () =>
    mutate(
      { model: from },
      { onError: (error) => showFailure(t`Could not go back to ${before}`, error) },
    );
  return (
    <View px="$2" py="$1.5">
      <ActionLine title={t`${now} answers in this session`} detail={t`${before} was overloaded.`}>
        <Button look="outline" height="$true" px="$3" busy={isPending} onPress={back}>
          {t`Back to ${before}`}
        </Button>
      </ActionLine>
    </View>
  );
}

export function useSwitchedGlance(session: AgentSession): Glance | undefined {
  const provider = useSessionProvider(session);
  const { id, switchedFrom: from } = session;
  if (!from) return undefined;
  const before = modelName(from, provider);
  const now = modelOf(session, provider);
  return {
    name: 'switched',
    icon: ArrowLeftRight,
    words: t`${now} instead of ${before}`,
    inShort: now,
    count: now,
    opened: <Switched sessionId={id} from={from} before={before} now={now} />,
  };
}
