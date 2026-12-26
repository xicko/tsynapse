import type { Device } from '@tsynapse/api';
import { EmptyState, FadeIn } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactNode } from 'react';
import { Keyboard, Platform } from 'react-native';
import { SizableText, Tabs, View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { AgentOnPhone } from '@/features/test-phones/phone-in-use';
import { PaneWidth, useHasDetails } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';

import { ActionsTab } from './actions-tab';
import { ChooseDevice, PhoneHeader } from './phone-header';
import { sectionNamed, sections, useRemoteStore, type Section } from './remote-store';
import { ScreenPane } from './screen/screen-pane';
import { TerminalTab } from './terminal-tab';
import { ToolsTab } from './tools-tab';

type Shown = (typeof sections)[number];

const firstSection: Section = 'actions';
const isLarge = (section: string) => section === 'screen' || section === 'terminal';
const large = sections.filter(({ value }) => isLarge(value));
const small = sections.filter(({ value }) => !isLarge(value));
const controlsWidth = 380;
const filling = { flex: 1 } as const;
const reachable = Platform.OS === 'web' ? {} : { accessible: true };

function findSelected(devices: readonly Device[], chosenId: string | null): Device | undefined {
  const ready = devices.filter((device) => adbAddress(device) !== undefined);
  if (chosenId !== null) return ready.find(({ id }) => id === chosenId);
  return ready.length === 1 ? ready[0] : undefined;
}

type SectionTabsProps = {
  readonly label?: string;
  readonly shown: readonly Shown[];
  readonly section: Section;
  readonly onSection: (section: string) => void;
  readonly children: ReactNode;
};

function SectionTabs({
  label = 'Remote control',
  shown,
  section,
  onSection,
  children,
}: SectionTabsProps) {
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
        aria-label={label}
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
  const [smallSection, setSmallSection] = useState<Section>(
    isLarge(section) ? firstSection : section,
  );
  const [largeSection, setLargeSection] = useState<Section>(
    section === 'screen' ? 'screen' : 'terminal',
  );
  const hasColumn = useHasDetails();
  if (isLarge(section) && section !== largeSection) setLargeSection(section);
  if (!isLarge(section) && section !== smallSection) setSmallSection(section);
  const largeViews = (
    <>
      <Tabs.Content value="screen" flex={1}>
        <ScreenPane key={device.id} device={device} />
      </Tabs.Content>
      <Tabs.Content value="terminal" flex={1}>
        <TerminalTab key={device.id} device={device} draft={draft} onDraft={setDraft} />
      </Tabs.Content>
    </>
  );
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
        {largeViews}
        {controls}
      </SectionTabs>
    );
  }
  return (
    <XStack flex={1}>
      <View flex={1} minW={0}>
        <SectionTabs
          label="Screen or terminal"
          shown={large}
          section={largeSection}
          onSection={onSection}
        >
          {largeViews}
        </SectionTabs>
      </View>
      <View width={controlsWidth} borderLeftWidth={1} borderColor="$borderColor">
        <PaneWidth value={controlsWidth}>
          <SectionTabs shown={small} section={smallSection} onSection={onSection}>
            {controls}
          </SectionTabs>
        </PaneWidth>
      </View>
    </XStack>
  );
}

function useSection() {
  const { section: remembered, showSection, screenRequest } = useRemoteStore();
  const [answered, setAnswered] = useState(screenRequest);
  const address = useLocalSearchParams();
  const [section, setSection] = useState<Section>(
    () => sectionNamed(textIn(address, 'section')) ?? remembered ?? firstSection,
  );
  if (answered !== screenRequest) {
    setAnswered(screenRequest);
    if (screenRequest) setSection('screen');
  }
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
  const { deviceId: chosenId, selectDevice, askForScreen } = useRemoteStore();
  const { section, openSection } = useSection();
  const phones = devices.filter(isAndroid);
  const selected = findSelected(phones, chosenId);
  const selectedId = selected?.id;

  const show = (name: string) => {
    openSection(name);
    if (name === 'screen' && selectedId !== undefined) askForScreen(selectedId);
  };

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
        <ChooseDevice phones={phones} />
        <EmptyState
          title="No device selected"
          message="Select the Android device to control. It needs wireless debugging and an ADB port."
        />
      </>
    );
  }
  return (
    <>
      <PhoneHeader
        key={`${selected.id} ${adbAddress(selected)}`}
        device={selected}
        phones={phones}
      />
      <AgentOnPhone key={selected.id} device={selected} />
      <RemotePanel device={selected} section={section} onSection={show} />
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
