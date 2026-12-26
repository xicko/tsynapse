import type { Node, WithheldCapability } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { ownerAgrees } from '@/lock/authenticate';
import { timeAgo } from '@/time/format-time';

import { capabilityName, howToTrust, sentence, type TrustedCapability } from './capabilities';
import { useTrust } from './trust-queries';

type Given = NonNullable<Node['trust']>['given'][number];

const uses: Readonly<Record<TrustedCapability, string>> = {
  adb: 'control phones',
  terminal: 'open a terminal',
  agent: 'run coding agents',
  backup: 'keep copies of the backups',
  folders: 'sync folders',
};

const consequences: Readonly<Record<TrustedCapability, string>> = {
  adb: 'The hub controls your phones through this computer. It then also gets the PIN and the text that you type for a phone.',
  terminal:
    'Everyone who can use this hub can then open a shell on this computer and run any command on it.',
  agent:
    'Everyone who can use this hub can then start coding agents on this computer, in the folders that were chosen there.',
  backup:
    'This computer then gets everything that is on the hub: notes, notifications, conversations and files. The copies are not encrypted, so whoever can read its disk can read them.',
  folders:
    'Everyone who can use this hub can then choose a folder in the home folder of this computer. What is in it comes to the other computers that hold it, and what changes or is deleted there changes here, too.',
};

const endings: Readonly<Partial<Record<TrustedCapability, string>>> = {
  terminal: 'Every terminal on this computer ends at once, with what runs in it.',
  agent: 'Every agent on this computer ends at once.',
};

async function agrees(name: string, capability: TrustedCapability): Promise<boolean> {
  const agreed = await confirm({
    title: `Allow ${name} to ${uses[capability]}?`,
    message: consequences[capability],
    confirmLabel: 'Allow',
  });
  return agreed && (await ownerAgrees(`Allow ${name} to ${uses[capability]}`));
}

type TrustButtonProps = {
  readonly node: Pick<Node, 'id' | 'displayName'>;
  readonly capability: TrustedCapability;
  readonly label?: string;
};

export function AllowButton({ node, capability, label = 'Allow' }: TrustButtonProps) {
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
      {label}
    </Button>
  );
}

export function TakeBackButton({ node, capability, label = 'Take back' }: TrustButtonProps) {
  const { mutate, isPending } = useTrust(node.id, capability);
  const takeBack = async () => {
    const message = endings[capability];
    const title = `${label} ${capabilityName(capability)} from ${node.displayName}?`;
    if (message && !(await confirm({ title, message, confirmLabel: label, destroys: true })))
      return;
    mutate(false);
  };
  return (
    <Button
      size="$3"
      minH={44}
      look="outline"
      busy={isPending}
      aria-label={`${label} ${capabilityName(capability)} from ${node.displayName}`}
      onPress={() => void takeBack()}
    >
      {label}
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
  return (
    <XStack gap="$3" items="center">
      <YStack flex={1} minW={0} gap="$1">
        <Text fontSize="$2" fontWeight="500">{`May ${uses[capability]}`}</Text>
        <Text fontSize="$2" color="$textMuted">
          {whoAllowed(given, now)}
        </Text>
      </YStack>
      {source === 'app' ? <TakeBackButton node={node} capability={capability} /> : null}
    </XStack>
  );
}
