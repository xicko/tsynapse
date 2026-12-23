import type { Device } from '@tsynapse/api';
import { EmptyState, FadeIn } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactNode } from 'react';
import { Keyboard, Platform } from 'react-native';
import { SizableText, Tabs, View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { PaneWidth, useHasDetails } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';

import { ActionsTab } from './actions-tab';
import { ChooseDevice, PhoneHeader } from './phone-header';
import { sectionNamed, sections, useRemoteStore, type Section } from './remote-store';
import { TerminalTab } from './terminal-tab';
import { ToolsTab } from './tools-tab';

type Shown = (typeof sections)[number];

const firstSection: Section = 'actions';
const besideTerminal = sections.filter(({ value }) => value !== 'terminal');
const controlsWidth = 380;
const filling = { flex: 1 } as const;
const reachable = Platform.OS === 'web' ? {} : { accessible: true };

function findSelected(devices: readonly Device[], chosenId: string | null): Device | undefined {
  const ready = devices.filter((device) => adbAddress(device) !== undefined);
  if (chosenId !== null) return ready.find(({ id }) => id === chosenId);
  return ready.length === 1 ? ready[0] : undefined;
}

type SectionTabsProps = {
  readonly shown: readonly Shown[];
  readonly section: Section;
  readonly onSection: (section: string) => void;
  readonly children: ReactNode;
};

function SectionTabs({ shown, section, onSection, children }: SectionTabsProps) {
  return (
    <Tabs
      flex={1}
      flexDirection="column"
      orientation="horizontal"
      activationMode="manual"
      value={section}
      onValueChange={onSection}
    >
      <Tabs.List
        rounded={0}
        bg="$background"
        borderBottomWidth={1}
        borderBottomColor="$borderColor"
        aria-label="Remote control"
      >
        {shown.map(({ value, title }) => (
          <Tabs.Tab
            key={value}
            value={value}
            {...reachable}
            grow={1}
            shrink={1}
            flexBasis={0}
            minH={44}
            bg="$background"
            pressStyle={{ bg: '$backgroundPress' }}
            borderBottomWidth={2}
            borderBottomColor={section === value ? '$accentText' : 'transparent'}
          >
            <SizableText>{title}</SizableText>
          </Tabs.Tab>
        ))}
      </Tabs.List>
      {children}
    </Tabs>
  );
}

type RemotePanelProps = {
  readonly device: Device;
  readonly section: Section;
  readonly onSection: (section: string) => void;
};

function RemotePanel({ device, section, onSection }: RemotePanelProps) {
  const [draft, setDraft] = useState('');
  const hasColumn = useHasDetails();
  const terminal = <TerminalTab key={device.id} device={device} draft={draft} onDraft={setDraft} />;
  const controls = (
    <>
      <Tabs.Content value="actions" flex={1}>
        <FadeIn quick style={filling}>
          <ActionsTab key={device.id} device={device} />
        </FadeIn>
      </Tabs.Content>
      <Tabs.Content value="tools" flex={1}>
        <FadeIn quick style={filling}>
          <ToolsTab key={device.id} device={device} />
        </FadeIn>
      </Tabs.Content>
    </>
  );
  if (!hasColumn) {
    return (
      <SectionTabs shown={sections} section={section} onSection={onSection}>
        <Tabs.Content value="terminal" flex={1}>
          {terminal}
        </Tabs.Content>
        {controls}
      </SectionTabs>
    );
  }
  return (
    <XStack flex={1}>
      <View flex={1} minW={0} role="region" aria-label="Terminal">
        {terminal}
      </View>
      <View width={controlsWidth} borderLeftWidth={1} borderColor="$borderColor">
        <PaneWidth value={controlsWidth}>
          <SectionTabs
            shown={besideTerminal}
            section={section === 'terminal' ? firstSection : section}
            onSection={onSection}
          >
            {controls}
          </SectionTabs>
        </PaneWidth>
      </View>
    </XStack>
  );
}

function useSection() {
  const { section: remembered, showSection } = useRemoteStore();
  const address = useLocalSearchParams();
  const [section, setSection] = useState<Section>(
    () => sectionNamed(textIn(address, 'section')) ?? remembered ?? firstSection,
  );
  useKeepInAddress({ section: section === firstSection ? undefined : section });

  const openSection = (name: string) => {
    const next = sectionNamed(name) ?? firstSection;
    Keyboard.dismiss();
    setSection(next);
    showSection(next);
  };
  return { section, openSection };
}

function Remote({ devices }: { readonly devices: readonly Device[] }) {
  const { deviceId: chosenId, selectDevice } = useRemoteStore();
  const { section, openSection } = useSection();
  const phones = devices.filter(isAndroid);
  const selected = findSelected(phones, chosenId);
  const selectedId = selected?.id;

  useEffect(() => {
    if (selectedId !== undefined && selectedId !== chosenId) selectDevice(selectedId);
  }, [selectedId, chosenId, selectDevice]);

  if (phones.length === 0) {
    return (
      <EmptyState
        title="No Android device yet"
        message="Android phones and tablets on your tailnet can be controlled from here."
      />
    );
  }
  if (!selected) {
    return (
      <>
        <ChooseDevice />
        <EmptyState
          title="No device selected"
          message="Select the Android device to control. It needs wireless debugging and an ADB port."
        />
      </>
    );
  }
  return (
    <>
      <PhoneHeader key={`${selected.id} ${adbAddress(selected)}`} device={selected} />
      <RemotePanel device={selected} section={section} onSection={openSection} />
    </>
  );
}

export function ShellScreen() {
  return (
    <View flex={1} bg="$background">
      <QueryView query={useDevices()} loading="Fetching devices…" failed="Failed to load devices">
        {(devices) => <Remote devices={devices} />}
      </QueryView>
    </View>
  );
}
