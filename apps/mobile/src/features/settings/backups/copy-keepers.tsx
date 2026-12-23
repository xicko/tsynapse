import type { BackupKeeper, BackupState, Node } from '@tsynapse/api';
import { Group } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { sentence } from '@/features/nodes/capabilities';
import { AllowButton, TakeBackButton } from '@/features/nodes/trust';

import { whenOf } from './backup-facts';
import { useCopyOffers } from './use-copy-offers';

type ComputerProps = {
  readonly name: string;
  readonly detail: string;
  readonly problem?: string | undefined;
  readonly children?: ReactNode;
};

function Computer({ name, detail, problem, children }: ComputerProps) {
  return (
    <XStack gap="$3" items="center" px="$4" py="$2.5" borderTopWidth={1} borderColor="$borderColor">
      <YStack flex={1} minW={0} gap="$0.5">
        <Text fontSize="$3" fontWeight="500">
          {name}
        </Text>
        {problem ? (
          <Text fontSize="$2" color="$dangerText">
            {problem}
          </Text>
        ) : null}
        <Text fontSize="$2" color="$textMuted">
          {detail}
        </Text>
      </YStack>
      {children}
    </XStack>
  );
}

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
      <Text fontSize="$2" color="$textMuted">
        {keepers.length + offers.length > 0
          ? 'A computer that you choose fetches each new backup by itself and keeps the last 14.'
          : 'No computer can keep copies now. It needs tsynapse and a connection to the hub.'}
      </Text>
      {keepers.length + offers.length > 0 ? (
        <Group>
          {keepers.map((keeper) => (
            <Computer
              key={keeper.nodeId}
              name={keeper.name}
              detail={detailOf(keeper, now)}
              problem={keeper.problem}
            >
              {keeper.fromSetting ? null : (
                <TakeBackButton
                  node={{ id: keeper.nodeId, displayName: keeper.name }}
                  capability="backup"
                  label="Stop"
                />
              )}
            </Computer>
          ))}
          {offers.map((node) => (
            <Computer key={node.id} name={node.displayName} detail={offerOf(node)}>
              {node.trust?.mayAllow ? <AllowButton node={node} capability="backup" /> : null}
            </Computer>
          ))}
        </Group>
      ) : null}
    </YStack>
  );
}
