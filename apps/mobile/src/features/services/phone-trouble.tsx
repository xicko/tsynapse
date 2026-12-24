import { TriangleAlert, X } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { useEffect } from 'react';
import { Text, XStack, YStack } from 'tamagui';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { pageEdge } from '@/components/page-column';
import { useNow } from '@/time/use-now';

import { useHiddenTroubles } from './hidden-troubles';
import { troublesOf, type Trouble } from './phone-troubles';
import { runRepair } from './repairs';
import { useOccasionalServiceState } from './service-state';

type TroubleCardProps = {
  readonly trouble: Trouble;
  readonly more: number;
  readonly onRepair: () => void;
  readonly onHide: () => void;
};

function TroubleCard({ trouble, more, onRepair, onHide }: TroubleCardProps) {
  return (
    <YStack
      role="alert"
      mx={pageEdge}
      my="$3"
      p="$3"
      gap="$2"
      rounded="$5"
      borderWidth={1}
      borderColor="$warningBorder"
      bg="$warningSurface"
    >
      <XStack gap="$2" items="center">
        <TriangleAlert size={20} color="$warningText" />
        <Text flex={1} fontSize="$3" fontWeight="600" color="$color">
          {trouble.title}
        </Text>
        <Button
          look="ghost"
          width={44}
          height={44}
          p={0}
          icon={X}
          aria-label={`Hide: ${trouble.title}`}
          onPress={onHide}
        />
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {more > 0 ? `${trouble.reason} And ${more} more under Services.` : trouble.reason}
      </Text>
      <Button look="primary" onPress={onRepair}>
        {trouble.action}
      </Button>
    </YStack>
  );
}

function Watched({ services }: { readonly services: BackgroundServices }) {
  const { data: state, refresh } = useOccasionalServiceState(services);
  const { hidden, hide, keepOnly } = useHiddenTroubles();
  const now = useNow();

  useEffect(() => {
    if (state) keepOnly(troublesOf(state, now).map(({ kind }) => kind));
  }, [state, now, keepOnly]);

  const troubles = state ? troublesOf(state, now) : [];
  const shown = troubles.filter(({ kind }) => !hidden.includes(kind));
  const [first] = shown;
  return (
    <Reveal open={first !== undefined}>
      {first ? (
        <TroubleCard
          trouble={first}
          more={shown.length - 1}
          onRepair={() =>
            runRepair(first.repair, {
              services,
              root: state?.root ?? null,
              onChanged: refresh,
            })
          }
          onHide={() => hide(first.kind)}
        />
      ) : null}
    </Reveal>
  );
}

export function PhoneTrouble() {
  const { services } = tsynapseNative;
  return services ? <Watched services={services} /> : null;
}
