import { t } from '@lingui/core/macro';
import {
  Bot,
  MessageCircleQuestion,
  MonitorSmartphone,
  SquareTerminal,
} from '@tamagui/lucide-icons';
import { Group, Row, Section, showToast } from '@tsynapse/ui';
import type { HomeWidgets, WidgetKind } from 'tsynapse-native';

import { Hint } from './service-rows';

const kinds = [
  {
    kind: 'devices',
    title: t`Devices`,
    label: t`Add the devices widget`,
    icon: MonitorSmartphone,
  },
  {
    kind: 'agents',
    title: t`Agents`,
    label: t`Add the widget for agents`,
    icon: Bot,
  },
  {
    kind: 'commands',
    title: t`Commands`,
    label: t`Add the widget for commands`,
    icon: SquareTerminal,
  },
  {
    kind: 'requests',
    title: t`Agents that wait`,
    label: t`Add the widget for agents that wait`,
    icon: MessageCircleQuestion,
  },
] as const;

const byHand = t`Hold the home screen and choose Widgets.`;

export function WidgetsSection({ widgets }: { readonly widgets: HomeWidgets }) {
  const add = (kind: WidgetKind) => {
    if (widgets.add(kind)) return;
    showToast({
      title: t`Could not add the widget from here`,
      message: byHand,
      tone: 'error',
    });
  };
  return (
    <Section label={t`Add a widget`}>
      {widgets.canAdd() ? (
        <Group>
          {kinds.map(({ kind, title, label, icon }) => (
            <Row
              key={kind}
              title={title}
              label={label}
              icon={icon}
              trailing={null}
              onPress={() => add(kind)}
            />
          ))}
        </Group>
      ) : (
        <Hint>{byHand}</Hint>
      )}
    </Section>
  );
}
