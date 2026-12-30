import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Hand, ScreenShare, SquareTerminal, Wrench } from '@tamagui/lucide-icons';
import { EmptyState, FadeIn, PageTabs, scale } from '@tsynapse/ui';
import { useIsFocused, useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactElement, type ReactNode } from 'react';
import { Keyboard } from 'react-native';
import { View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { adbAddress, isAndroid, takesControl } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { AgentOnPhone } from '@/features/test-phones/phone-in-use';
import { PaneWidth, useHasDetails } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';

import { ActionsTab } from './actions-tab';
import { usePhonesOnCable } from './adb-connections';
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
const controlsWidth = scale.width.narrow;
const filling = { flex: 1 } as const;
const icons = {
  screen: ScreenShare,
  actions: Hand,
  terminal: SquareTerminal,
  tools: Wrench,
} as const;

function findSelected(
  devices: readonly Device[],
  chosenId: string | null,
  onCable: ReadonlySet<string> | undefined,
): Device | undefined {
  if (chosenId !== null) {
    const chosen = devices.find(({ id }) => id === chosenId);
    return chosen && (takesControl(chosen) || (onCable?.has(chosenId) ?? true))
      ? chosen
      : undefined;
  }
  const ready = [
    devices.filter((device) => adbAddress(device) !== undefined),
    devices.filter(({ id }) => onCable?.has(id)),
    devices.filter(takesControl),
  ].find(({ length }) => length > 0);
  return ready?.length === 1 ? ready[0] : undefined;
}

type SectionTabsProps = {
  readonly label?: string;
  readonly shown: readonly Shown[];
  readonly section: Section;
  readonly onSection: (section: Section) => void;
  readonly children: ReactNode;
};

function SectionTabs({
  label = t`Remote control`,
  shown,
  section,
  onSection,
  children,
}: SectionTabsProps) {
  const tabs = shown.map(({ value, title }) => ({
    name: value,
    label: title,
    icon: icons[value],
  }));
  return (
    <PageTabs label={label} tabs={tabs} selected={section} waitsForPress onSelect={onSection}>
      {children}
    </PageTabs>
  );
}

type RemotePanelProps = {
  readonly device: Device;
  readonly section: Section;
  readonly onSection: (section: Section) => void;
};

function RemotePanel({ device, section, onSection }: RemotePanelProps) {
  const [smallSection, setSmallSection] = useState<Section>(
    isLarge(section) ? firstSection : section,
  );
  const [largeSection, setLargeSection] = useState<Section>(
    section === 'screen' ? 'screen' : 'terminal',
  );
  const hasColumn = useHasDetails();
  if (isLarge(section) && section !== largeSection) setLargeSection(section);
  if (!isLarge(section) && section !== smallSection) setSmallSection(section);
  const views: Readonly<Record<Section, ReactElement>> = {
    screen: <ScreenPane key={device.id} device={device} />,
    terminal: <TerminalTab key={device.id} device={device} />,
    actions: (
      <FadeIn quick style={filling}>
        <ActionsTab key={device.id} device={device} />
      </FadeIn>
    ),
    tools: (
      <FadeIn quick style={filling}>
        <ToolsTab key={device.id} device={device} />
      </FadeIn>
    ),
  };
  if (!hasColumn) {
    return (
      <SectionTabs shown={sections} section={section} onSection={onSection}>
        {views[section]}
      </SectionTabs>
    );
  }
  return (
    <XStack flex={1}>
      <View flex={1} minW={0}>
        <SectionTabs
          label={t`Screen or terminal`}
          shown={large}
          section={largeSection}
          onSection={onSection}
        >
          {views[largeSection]}
        </SectionTabs>
      </View>
      <View width={controlsWidth} borderLeftWidth="$line.hairline" borderColor="$borderColor">
        <PaneWidth value={controlsWidth}>
          <SectionTabs shown={small} section={smallSection} onSection={onSection}>
            {views[smallSection]}
          </SectionTabs>
        </PaneWidth>
      </View>
    </XStack>
  );
}

function useSection() {
  const remembered = useRemoteStore((state) => state.section);
  const showSection = useRemoteStore((state) => state.showSection);
  const screenRequest = useRemoteStore((state) => state.screenRequest);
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

  const openSection = (next: Section) => {
    Keyboard.dismiss();
    setSection(next);
    showSection(next);
  };
  return { section, openSection };
}

function Remote({ devices }: { readonly devices: readonly Device[] }) {
  const chosenId = useRemoteStore((state) => state.deviceId);
  const selectDevice = useRemoteStore((state) => state.selectDevice);
  const askForScreen = useRemoteStore((state) => state.askForScreen);
  const { section, openSection } = useSection();
  const { phones: onCable } = usePhonesOnCable(useIsFocused());
  const phones = devices.filter(isAndroid);
  const selected = findSelected(phones, chosenId, onCable);
  const selectedId = selected?.id;

  const show = (name: Section) => {
    openSection(name);
    if (name === 'screen' && selectedId !== undefined) askForScreen(selectedId);
  };

  useEffect(() => {
    if (selectedId !== undefined && selectedId !== chosenId) selectDevice(selectedId);
  }, [selectedId, chosenId, selectDevice]);

  if (phones.length === 0) {
    return (
      <EmptyState
        title={t`No Android device yet`}
        message={t`Android phones and tablets on your tailnet can be controlled from here.`}
      />
    );
  }
  if (!selected) {
    return (
      <>
        <ChooseDevice phones={phones} />
        <EmptyState
          title={t`No device selected`}
          message={t`Select the Android device to control. It needs an ADB port, or the cable of one of your computers.`}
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
      <QueryView
        query={useDevices()}
        loading={t`Fetching devices…`}
        failed={t`Failed to load devices`}
      >
        {(devices) => <Remote devices={devices} />}
      </QueryView>
    </View>
  );
}
