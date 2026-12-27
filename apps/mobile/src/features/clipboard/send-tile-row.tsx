import { t } from '@lingui/core/macro';
import { Group, Reveal, Row, showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';
import { tsynapseNative, type PhoneClipboard, type TileOutcome } from 'tsynapse-native';

const nextSteps: Readonly<Partial<Record<TileOutcome, { title: string; message: string }>>> = {
  there: {
    title: t`The tile is in the quick settings`,
    message: t`Copy something, pull them down and press “Send what I copied”.`,
  },
  'by-hand': {
    title: t`Android lets you add it yourself`,
    message: t`Open the quick settings, press the pencil and add the tile “Send what I copied”.`,
  },
};

function OfferRow({ clipboard }: { readonly clipboard: PhoneClipboard }) {
  const [isThere, setIsThere] = useState(clipboard.hasTile);
  const [asking, setAsking] = useState(false);
  const add = async () => {
    setAsking(true);
    const outcome = await clipboard.addTile().catch(() => 'by-hand' as const);
    setAsking(false);
    setIsThere(outcome === 'there');
    const next = nextSteps[outcome];
    if (next) showToast(next);
  };
  return (
    <Reveal open={!isThere}>
      <YStack pt="$3" gap="$2">
        <Group>
          <Row
            title={t`Tile to send copied texts`}
            icon="systemBar"
            busy={asking}
            trailing={null}
            onPress={() => void add()}
          />
        </Group>
      </YStack>
    </Reveal>
  );
}

export function SendTileRow() {
  const { clipboard } = tsynapseNative;
  return clipboard ? <OfferRow clipboard={clipboard} /> : null;
}
