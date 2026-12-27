import { t } from '@lingui/core/macro';
import type { BackupKeeper, BackupState, Node } from '@tsynapse/api';
import { Group, InfoRow, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { sentence } from '@/features/nodes/capabilities';
import { AllowButton, TakeBackButton } from '@/features/nodes/trust';

import { whenOf } from './backup-facts';
import { useCopyOffers } from './use-copy-offers';

function detailOf({ copiedAt, connected }: BackupKeeper, now: number): string {
  const copied = copiedAt ? `Last copy: ${whenOf(copiedAt, now)}` : 'No copy yet';
  return connected ? copied : `${copied}. Not connected now`;
}

function offerOf({ trust }: Node): string {
  return trust?.mayAllow
    ? 'Can keep copies'
    : sentence(trust?.refusal ?? 'this device cannot allow it');
}

type CopyKeepersProps = { readonly state: BackupState; readonly now: number };

export function CopyKeepers({ state, now }: CopyKeepersProps) {
  const { keepers } = state.copies;
  const offers = useCopyOffers();
  return (
    <YStack gap="$2">
      <Text fontSize="$3" fontWeight="600" role="heading">
        Copies on other computers
      </Text>
      {keepers.length + (offers?.length ?? 0) > 0 ? (
        <Group>
          {keepers.map((keeper) => (
            <InfoRow
              key={keeper.nodeId}
              title={keeper.name}
              icon="copyElsewhere"
              detail={detailOf(keeper, now)}
              problem={keeper.problem}
            >
              {keeper.fromSetting ? null : (
                <TakeBackButton
                  node={{ id: keeper.nodeId, displayName: keeper.name }}
                  capability="backup"
                  label={t`Stop`}
                  spoken={t`Stop copies of the backups from ${keeper.name}`}
                />
              )}
            </InfoRow>
          ))}
          {offers?.map((node) => (
            <InfoRow key={node.id} title={node.displayName} icon="computer" detail={offerOf(node)}>
              {node.trust?.mayAllow ? <AllowButton node={node} capability="backup" /> : null}
            </InfoRow>
          ))}
        </Group>
      ) : offers ? (
        <Text fontSize="$2" color="$textMuted">
          No computer is connected that can keep copies.
        </Text>
      ) : null}
    </YStack>
  );
}
