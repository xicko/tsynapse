import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';
import { Bell } from '@tamagui/lucide-icons';

import { useComputers } from '@/features/agents/use-computers';
import { toldElsewhere } from '@/hub/let-pass';

import { useChangeAgentWatch, useSilentComputers } from './agent-watch-queries';

export function WatchOffer({ nodeIds }: { readonly nodeIds: readonly Node['id'][] }) {
  const computers = useComputers();
  const silent = useSilentComputers(nodeIds);
  const names = silent.map((nodeId) => computers.nameOf(nodeId)).join(', ');
  const { mutateAsync, isPending } = useChangeAgentWatch(names);
  if (silent.length === 0) return null;
  const turnOn = async () => {
    const agrees = await confirm({
      title: t`Tell you when they wait?`,
      message: t`You get a message when one waits for you or is done. This adds hooks to their settings on ${names}. Codex asks for a yes at its next start.`,
      confirmLabel: t`Tell me`,
      icon: 'ring',
      because: 'access',
    });
    if (!agrees) return;
    for (const nodeId of silent) await mutateAsync({ nodeId, on: true }).catch(toldElsewhere);
  };
  return (
    <Button
      look="outline"
      self="flex-start"
      mt="$2"
      icon={Bell}
      busy={isPending}
      onPress={() => void turnOn()}
    >{t`Tell me when they wait`}</Button>
  );
}
