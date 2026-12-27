import { TriangleAlert, X } from '@tamagui/lucide-icons';
import { Button, IconButton, Reveal, Text } from '@tsynapse/ui';
import { useEffect } from 'react';
import { XStack, YStack } from 'tamagui';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { pageEdge } from '@/components/page-column';
import { useNow } from '@/time/use-now';

import { useHiddenTroublesStore } from './hidden-troubles';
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
      borderWidth="$line.hairline"
      borderColor="$warningBorder"
      bg="$warningSurface"
    >
      <XStack gap="$2" items="center">
        <TriangleAlert size="$icon.standard" color="$warningText" />
        <Text flex={1} fontSize="$3" fontWeight="600" color="$color">
          {trouble.title}
        </Text>
        <IconButton label={`Hide: ${trouble.title}`} icon={X} onPress={onHide} />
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
  const hidden = useHiddenTroublesStore((state) => state.hidden);
  const hide = useHiddenTroublesStore((state) => state.hide);
  const keepOnly = useHiddenTroublesStore((state) => state.keepOnly);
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
