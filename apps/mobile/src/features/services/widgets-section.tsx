import { Bot, MonitorSmartphone } from '@tamagui/lucide-icons';
import { Group, Row, Section, showToast } from '@tsynapse/ui';
import type { HomeWidgets, WidgetKind } from 'tsynapse-native';

import { Hint } from './service-rows';

const kinds = [
  { kind: 'devices', title: 'Add the devices widget', icon: MonitorSmartphone },
  { kind: 'requests', title: 'Add the widget for agents that wait', icon: Bot },
] as const;

export function WidgetsSection({ widgets }: { readonly widgets: HomeWidgets }) {
  const add = (kind: WidgetKind) => {
    if (widgets.add(kind)) return;
    showToast({
      title: 'The widget could not be added from here',
      message: 'Hold the home screen and choose Widgets.',
      tone: 'error',
    });
  };
  return (
    <Section label="Home screen">
      {widgets.canAdd() ? (
        <Group>
          {kinds.map(({ kind, title, icon }) => (
            <Row key={kind} title={title} icon={icon} trailing={null} onPress={() => add(kind)} />
          ))}
        </Group>
      ) : null}
      <Hint>
        Hold the home screen and choose Widgets to find them there. They show no command that an
        agent wants to run.
      </Hint>
    </Section>
  );
}
