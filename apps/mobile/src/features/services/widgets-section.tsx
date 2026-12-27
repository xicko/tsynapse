import { Bot, MonitorSmartphone, SquareTerminal } from '@tamagui/lucide-icons';
import { Group, Row, Section, showToast } from '@tsynapse/ui';
import type { HomeWidgets, WidgetKind } from 'tsynapse-native';

import { Hint } from './service-rows';

const kinds = [
  {
    kind: 'devices',
    title: 'Devices',
    label: 'Add the devices widget',
    icon: MonitorSmartphone,
  },
  {
    kind: 'commands',
    title: 'Commands',
    label: 'Add the widget for commands',
    icon: SquareTerminal,
  },
  {
    kind: 'requests',
    title: 'Agents that wait',
    label: 'Add the widget for agents that wait',
    icon: Bot,
  },
] as const;

const byHand = 'Hold the home screen and choose Widgets.';

export function WidgetsSection({ widgets }: { readonly widgets: HomeWidgets }) {
  const add = (kind: WidgetKind) => {
    if (widgets.add(kind)) return;
    showToast({
      title: 'The widget could not be added from here',
      message: byHand,
      tone: 'error',
    });
  };
  return (
    <Section label="Add a widget">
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
