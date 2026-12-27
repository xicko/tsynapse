import type { Node } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';
import { Bell } from '@tamagui/lucide-icons';

import { useComputers } from '@/features/agents/use-computers';

import { useChangeAgentWatch, useSilentComputers } from './agent-watch-queries';

const inWords = new Intl.ListFormat('en', { type: 'conjunction' });

export function WatchOffer({ nodeIds }: { readonly nodeIds: readonly Node['id'][] }) {
  const computers = useComputers();
  const silent = useSilentComputers(nodeIds);
  const names = inWords.format(silent.map((nodeId) => computers.nameOf(nodeId)));
  const { mutateAsync, isPending } = useChangeAgentWatch(names);
  if (silent.length === 0) return null;
  const turnOn = async () => {
    const agrees = await confirm({
      title: 'Tell you when they wait?',
      message: `You hear when one waits for you or is done. This adds hooks to their settings on ${names}. Codex asks for a yes at its next start.`,
      confirmLabel: 'Tell me',
      icon: 'ring',
    });
    if (!agrees) return;
    for (const nodeId of silent) await mutateAsync({ nodeId, on: true }).catch(() => undefined);
  };
  return (
    <Button
      look="outline"
      self="flex-start"
      mt="$2"
      icon={Bell}
      busy={isPending}
      onPress={() => void turnOn()}
    >
      Tell me when they wait
    </Button>
  );
}
