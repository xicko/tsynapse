import { t } from '@lingui/core/macro';
import { TriangleAlert, X } from '@tamagui/lucide-icons';
import { Button, IconButton, Reveal, showToast, Spoken, Text } from '@tsynapse/ui';
import { useEffect } from 'react';
import { XStack } from 'tamagui';
import { tsynapseNative, type BackgroundServices } from 'tsynapse-native';

import { pageEdge } from '@/components/page-column';
import { useNow } from '@/time/use-now';

import { useHiddenTroublesStore } from './hidden-troubles';
import { type PhoneTroubleKind, troublesOf, type Trouble } from './phone-troubles';
import { runRepair } from './repairs';
import { useOccasionalServiceState } from './service-state';

type TroubleCardProps = {
  readonly trouble: Trouble;
  readonly more: number;
  readonly onRepair: () => void;
  readonly onHide: () => void;
};

const moreText = (more: number) => t`And ${more} more under Background services.`;

function TroubleCard({ trouble, more, onRepair, onHide }: TroubleCardProps) {
  return (
    <Spoken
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
        <IconButton label={t`Hide: ${{ title: trouble.title }}`} icon={X} onPress={onHide} />
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {more > 0 ? `${trouble.reason} ${moreText(more)}` : trouble.reason}
      </Text>
      <Button look="primary" onPress={onRepair}>
        {trouble.action}
      </Button>
    </Spoken>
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

  const putAway = (kind: PhoneTroubleKind) => {
    if (kind !== 'codes') {
      hide(kind);
      return;
    }
    services.keepCodesHere();
    showToast({ title: t`One-time codes stay on this phone` });
    refresh();
  };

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
          onHide={() => putAway(first.kind)}
        />
      ) : null}
    </Reveal>
  );
}

export function PhoneTrouble() {
  const { services } = tsynapseNative;
  return services ? <Watched services={services} /> : null;
}
