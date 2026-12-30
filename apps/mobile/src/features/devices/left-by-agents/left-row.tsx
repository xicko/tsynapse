import type { AgentLeftover, Node } from '@tsynapse/api';
import { Row, showMenu, Text } from '@tsynapse/ui';

import { useNow } from '@/time/use-now';

import { detailOf, nameOf, sizeText } from './left-by-agents-words';
import { useBuildRemoval } from './use-build-removal';
import { useLeftMenu } from './use-left-menu';

type LeftRowProps = { readonly node: Node; readonly left: AgentLeftover };

export function LeftRow({ node, left }: LeftRowProps) {
  const now = useNow();
  const { action, isPending } = useBuildRemoval(node, left);
  const menuOf = useLeftMenu(node);
  const actions = [...menuOf(left), ...action];
  const name = nameOf(left);
  const detail = detailOf(left, now);
  return (
    <Row
      icon="folder"
      title={name}
      titleLines={2}
      detail={detail}
      label={[name, sizeText(left), detail].filter(Boolean).join(', ')}
      trailing={
        <Text fontSize="$2" color="$textMuted">
          {sizeText(left)}
        </Text>
      }
      busy={isPending}
      actions={actions}
      onPress={(event) => showMenu(name, actions, event)}
    />
  );
}
