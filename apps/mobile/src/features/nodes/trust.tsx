import { t } from '@lingui/core/macro';
import type { Node, WithheldCapability } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';

import { ownerAgrees } from '@/lock/authenticate';
import { sentence } from '@/sentences/sentence';
import { timeAgo } from '@/time/format-time';

import { capabilityIcon, howToTrust, type TrustedCapability } from './capabilities';
import { NodeNote } from './node-note';
import { useTrust } from './trust-queries';

type Given = NonNullable<Node['trust']>['given'][number];

type Said = {
  readonly allow: (name: string) => string;
  readonly ask: (name: string) => string;
  readonly allowed: string;
  readonly withheld: string;
  readonly takeBack: (name: string) => string;
};

const said: Readonly<Record<TrustedCapability, Said>> = {
  adb: {
    allow: (name) => t`Allow ${name} to control phones`,
    ask: (name) => t`Allow ${name} to control phones?`,
    allowed: t`May control phones`,
    withheld: t`Not allowed to control phones yet`,
    takeBack: (name) => t`Stop allowing ${name} to control phones`,
  },
  terminal: {
    allow: (name) => t`Allow ${name} to open a terminal`,
    ask: (name) => t`Allow ${name} to open a terminal?`,
    allowed: t`May open a terminal`,
    withheld: t`Not allowed to open a terminal yet`,
    takeBack: (name) => t`Stop allowing ${name} to open a terminal`,
  },
  agent: {
    allow: (name) => t`Allow ${name} to run AI agents`,
    ask: (name) => t`Allow ${name} to run AI agents?`,
    allowed: t`May run AI agents`,
    withheld: t`Not allowed to run AI agents yet`,
    takeBack: (name) => t`Stop allowing ${name} to run AI agents`,
  },
  backup: {
    allow: (name) => t`Allow ${name} to keep copies of the backups`,
    ask: (name) => t`Allow ${name} to keep copies of the backups?`,
    allowed: t`May keep copies of the backups`,
    withheld: t`Not allowed to keep copies of the backups yet`,
    takeBack: (name) => t`Stop allowing ${name} to keep copies of the backups`,
  },
  folders: {
    allow: (name) => t`Allow ${name} to sync folders`,
    ask: (name) => t`Allow ${name} to sync folders?`,
    allowed: t`May sync folders`,
    withheld: t`Not allowed to sync folders yet`,
    takeBack: (name) => t`Stop allowing ${name} to sync folders`,
  },
  explorer: {
    allow: (name) => t`Allow ${name} to show all its files`,
    ask: (name) => t`Allow ${name} to show all its files?`,
    allowed: t`May show all its files`,
    withheld: t`Not allowed to show its files yet`,
    takeBack: (name) => t`Stop allowing ${name} to show its files`,
  },
  camera: {
    allow: (name) => t`Allow ${name} to show its camera`,
    ask: (name) => t`Allow ${name} to show its camera?`,
    allowed: t`May show its camera`,
    withheld: t`Not allowed to show its camera yet`,
    takeBack: (name) => t`Stop allowing ${name} to show its camera`,
  },
};

const consequences: Readonly<Record<TrustedCapability, string>> = {
  adb: t`The hub controls your phones through it. It sees the PIN and the text that you type for them.`,
  terminal: t`Everyone on this hub can then run any command there.`,
  agent: t`Everyone on this hub can then start agents there, in the chosen folders.`,
  backup: t`It gets everything on the hub, not encrypted. Whoever can read its disk can read it all.`,
  folders: t`Everyone on this hub can then sync folders of its home folder. What is deleted elsewhere is deleted there, too.`,
  explorer: t`Everyone on this hub can then open, change and delete all files of its user account there.`,
  camera: t`Only its owner can then see its camera live. The computer says so each time.`,
};

type Ending = { readonly ask: (name: string) => string; readonly message: string };

const endings: Readonly<Partial<Record<TrustedCapability, Ending>>> = {
  terminal: {
    ask: (name) => t`Stop allowing ${name} to open a terminal?`,
    message: t`Every terminal on this computer ends immediately, with what runs in it.`,
  },
  agent: {
    ask: (name) => t`Stop allowing ${name} to run AI agents?`,
    message: t`Every agent on this computer ends immediately.`,
  },
};

async function agrees(name: string, capability: TrustedCapability): Promise<boolean> {
  const agreed = await confirm({
    title: said[capability].ask(name),
    message: consequences[capability],
    confirmLabel: t`Allow`,
    icon: 'agree',
    because: 'access',
  });
  return agreed && (await ownerAgrees(said[capability].allow(name)));
}

type TrustButtonProps = {
  readonly node: Pick<Node, 'id' | 'displayName'>;
  readonly capability: TrustedCapability;
  readonly label?: string;
};

export function AllowButton({ node, capability, label = t`Allow` }: TrustButtonProps) {
  const { mutate, isPending } = useTrust(node.id, capability);
  const allow = async () => {
    if (await agrees(node.displayName, capability)) mutate(true);
  };
  return (
    <Button
      px="$3"
      busy={isPending}
      aria-label={said[capability].allow(node.displayName)}
      onPress={() => void allow()}
    >
      {label}
    </Button>
  );
}

type TakeBackButtonProps = TrustButtonProps & { readonly spoken?: string };

export function TakeBackButton({
  node: { id, displayName },
  capability,
  label = t`Take back`,
  spoken = said[capability].takeBack(displayName),
}: TakeBackButtonProps) {
  const { mutate, isPending } = useTrust(id, capability);
  const takeBack = async () => {
    const ending = endings[capability];
    const agreed =
      !ending ||
      (await confirm({
        title: ending.ask(displayName),
        message: ending.message,
        confirmLabel: label,
        icon: 'takeBack',
        because: 'lost',
      }));
    if (agreed) mutate(false);
  };
  return (
    <Button
      px="$3"
      look="outline"
      busy={isPending}
      aria-label={spoken}
      onPress={() => void takeBack()}
    >
      {label}
    </Button>
  );
}

function howElse(node: Node, { capability, reason }: WithheldCapability): string {
  const { trust } = node;
  const setting = t`${{ howToTrust: howToTrust(node.id, capability) }} The hub says: ${reason}.`;
  if (!trust) return setting;
  return `${sentence(trust.refusal ?? t`this device cannot allow it`)} ${setting}`;
}

type WithheldProps = { readonly node: Node; readonly withheld: WithheldCapability };

export function Withheld({ node, withheld }: WithheldProps) {
  const { capability } = withheld;
  const mayAllow = node.trust?.mayAllow === true;
  return (
    <NodeNote
      icon={capabilityIcon(capability)}
      title={said[capability].withheld}
      tone="$warningText"
      detail={mayAllow ? undefined : howElse(node, withheld)}
    >
      {mayAllow ? <AllowButton node={node} capability={capability} /> : null}
    </NodeNote>
  );
}

function whoAllowed({ source, by, at }: Given, now: number): string {
  if (source === 'setting') return t`Set on the hub, with hub.sh trust`;
  const allowed = by ? t`Allowed by ${by}` : t`Allowed by another device`;
  return at ? `${allowed}, ${timeAgo(at, now)}` : allowed;
}

type AllowedProps = { readonly node: Node; readonly given: Given; readonly now: number };

export function Allowed({ node, given, now }: AllowedProps) {
  const { capability, source } = given;
  return (
    <NodeNote
      icon={capabilityIcon(capability)}
      title={said[capability].allowed}
      detail={whoAllowed(given, now)}
    >
      {source === 'app' ? <TakeBackButton node={node} capability={capability} /> : null}
    </NodeNote>
  );
}
