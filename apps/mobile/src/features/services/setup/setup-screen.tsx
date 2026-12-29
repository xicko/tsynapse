import { t } from '@lingui/core/macro';
import { Button, LoadingState, Reveal, Text } from '@tsynapse/ui';
import { Redirect, router, useIsFocused } from 'expo-router';
import { useEffect, useState } from 'react';
import { ScrollView, View } from 'tamagui';
import { tsynapseNative, type BackgroundServices, type ServiceState } from 'tsynapse-native';

import { QuietCat } from '@/characters/quiet-cat';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { lastTab } from '@/navigation/last-tab';

import { useServiceState } from '../service-state';
import { finishSetup, isSetUp, mayUseRoot, stepsFor } from './first-steps';
import { RootCard } from './root-card';
import { StepCard } from './step-card';

function Leave() {
  const focused = useIsFocused();
  useEffect(finishSetup, []);
  return focused ? <Redirect href={`/${lastTab()}`} /> : null;
}

type StepsProps = {
  readonly services: BackgroundServices;
  readonly state: ServiceState;
  readonly onChanged: () => void;
};

function Steps({ services, state, onChanged }: StepsProps) {
  const [wasSetUp] = useState(() => isSetUp(state));
  const [steps] = useState(() => stepsFor(state));
  if (wasSetUp) return <Leave />;
  const next = steps.find(({ isDone }) => !isDone(state));
  const offersRoot = mayUseRoot(state);
  const isDone = !next && !offersRoot;
  const goOn = () => {
    finishSetup();
    router.replace(`/${lastTab()}`);
  };
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
        <Text color="$textMuted">
          {t`This phone is connected. Android asks for each of these once.`}
        </Text>
        {tsynapseNative.root && state.root ? (
          <RootCard phoneRoot={tsynapseNative.root} root={state.root} />
        ) : null}
        {steps.map((step) => (
          <StepCard
            key={step.title}
            step={step}
            services={services}
            done={step.isDone(state)}
            root={state.root}
            next={step === next && !offersRoot}
            onChanged={onChanged}
          />
        ))}
        <Reveal open={isDone} inGap="$4">
          <View items="center">
            <QuietCat scene="looksAround" />
          </View>
        </Reveal>
        <Button look={isDone ? 'primary' : 'outline'} onPress={goOn}>
          {isDone ? t`Start` : t`Not now`}
        </Button>
      </PageColumn>
    </ScrollView>
  );
}

function Setup({ services }: { readonly services: BackgroundServices }) {
  const { data: state, error, refresh } = useServiceState(services);
  if (state) return <Steps services={services} state={state} onChanged={refresh} />;
  if (error) return <Leave />;
  return <LoadingState message={t`Reading the settings of this phone…`} />;
}

export function SetupScreen() {
  const { services } = tsynapseNative;
  return services ? <Setup services={services} /> : <Leave />;
}
