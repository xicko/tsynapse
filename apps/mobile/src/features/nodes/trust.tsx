import type { Node, WithheldCapability } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { ownerAgrees } from '@/lock/authenticate';
import { timeAgo } from '@/time/format-time';

import { capabilityName, howToTrust, sentence } from './capabilities';
import { useTrust } from './trust-queries';

type Capability = WithheldCapability['capability'];
type Given = NonNullable<Node['trust']>['given'][number];

const uses: Readonly<Record<Capability, string>> = {
  adb: 'control phones',
  terminal: 'open a terminal',
  agent: 'run coding agents',
};

const consequences: Readonly<Record<Capability, string>> = {
  adb: 'The hub controls your phones through this computer. It then also gets the PIN and the text that you type for a phone.',
  terminal:
    'Everyone who can use this hub can then open a shell on this computer and run any command on it.',
  agent:
    'Everyone who can use this hub can then start coding agents on this computer, in the folders that were chosen there.',
};

async function agrees(name: string, capability: Capability): Promise<boolean> {
  const agreed = await confirm({
    title: `Allow ${name} to ${uses[capability]}?`,
    message: consequences[capability],
    confirmLabel: 'Allow',
  });
  return agreed && (await ownerAgrees(`Allow ${name} to ${uses[capability]}`));
}

function AllowButton({
  node,
  capability,
}: {
  readonly node: Node;
  readonly capability: Capability;
}) {
  const { mutate, isPending } = useTrust(node.id, capability);
  const allow = async () => {
    if (await agrees(node.displayName, capability)) mutate(true);
  };
  return (
    <Button
      size="$3"
      minH={44}
      busy={isPending}
      aria-label={`Allow ${node.displayName} to ${uses[capability]}`}
      onPress={() => void allow()}
    >
      Allow
    </Button>
  );
}

function explain(node: Node, { capability, reason }: WithheldCapability): string {
  const { trust } = node;
  if (trust?.mayAllow) return 'This computer offers it. The hub uses it after you allow it.';
  const setting = `${howToTrust(node.id, capability)} The hub says: ${reason}.`;
  if (!trust) return setting;
  return `${sentence(trust.refusal ?? 'this device cannot allow it')} ${setting}`;
}

type WithheldProps = { readonly node: Node; readonly withheld: WithheldCapability };

export function Withheld({ node, withheld }: WithheldProps) {
  const { capability } = withheld;
  return (
    <XStack gap="$3" items="center">
      <YStack flex={1} minW={0} gap="$1">
        <Text fontSize="$2" fontWeight="500" color="$warningText">
          {`Not allowed to ${uses[capability]} yet`}
        </Text>
        <Text fontSize="$2" color="$textMuted" select="text">
          {explain(node, withheld)}
        </Text>
      </YStack>
      {node.trust?.mayAllow ? <AllowButton node={node} capability={capability} /> : null}
    </XStack>
  );
}

function whoAllowed({ source, by, at }: Given, now: number): string {
  if (source === 'setting') return 'Set on the hub, in TSYN_TRUSTED_NODES';
  return `Allowed by ${by ?? 'another device'}${at ? `, ${timeAgo(at, now)}` : ''}`;
}

type AllowedProps = { readonly node: Node; readonly given: Given; readonly now: number };

export function Allowed({ node, given, now }: AllowedProps) {
  const { capability, source } = given;
  const { mutate, isPending } = useTrust(node.id, capability);
  return (
    <XStack gap="$3" items="center">
      <YStack flex={1} minW={0} gap="$1">
        <Text fontSize="$2" fontWeight="500">{`May ${uses[capability]}`}</Text>
        <Text fontSize="$2" color="$textMuted">
          {whoAllowed(given, now)}
        </Text>
      </YStack>
      {source === 'app' ? (
        <Button
          size="$3"
          minH={44}
          look="dangerGhost"
          busy={isPending}
          aria-label={`Take back ${capabilityName(capability)} from ${node.displayName}`}
          onPress={() => mutate(false)}
        >
          Take back
        </Button>
      ) : null}
    </XStack>
  );
}
