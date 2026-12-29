import { t } from '@lingui/core/macro';
import type { ReactNode } from 'react';
import { Spinner, View } from 'tamagui';
import { Button } from './button';
import { FadeIn } from './fade-in';
import { Reveal } from './reveal';
import { useSaidFailure } from './said-failures';
import { Spoken } from './spoken';
import { Text } from './text';

const shortWait = 200;

type RetryProps = {
  readonly onRetry?: (() => void) | undefined;
};

type MessageProps = {
  readonly picture?: ReactNode;
  readonly title: string;
  readonly message?: string | undefined;
};

function Centered({ children }: { readonly children: ReactNode }) {
  return (
    <View flex={1} justify="center" items="center" p="$5" gap="$3">
      {children}
    </View>
  );
}

type TitleProps = {
  readonly children: string;
  readonly danger?: boolean;
  readonly ofPage?: boolean;
};

function Title({ children, danger = false, ofPage = false }: TitleProps) {
  return (
    <Text
      {...(ofPage ? ({ role: 'heading', 'aria-level': 1 } as const) : {})}
      text="center"
      fontSize="$5"
      fontWeight={danger ? '700' : '600'}
      color={danger ? '$dangerText' : '$color'}
    >
      {children}
    </Text>
  );
}

function Message({ children }: { readonly children: string | undefined }) {
  if (!children) return null;
  return (
    <Text text="center" width="100%" maxW="$width.narrow" color="$textMuted">
      {children}
    </Text>
  );
}

function RetryButton({ onRetry }: RetryProps) {
  if (!onRetry) return null;
  return <Button shrink={0} onPress={onRetry}>{t`Retry`}</Button>;
}

function SaidThatItTakesLong() {
  useSaidFailure();
  return null;
}

type LoadingStateProps = RetryProps & {
  readonly message: string;
  readonly note?: string | undefined;
};

export function LoadingState({ message, note, onRetry }: LoadingStateProps) {
  return (
    <Spoken role="status" flex={1} justify="center" items="center" aria-busy>
      <FadeIn after={shortWait}>
        <Spinner aria-hidden size="large" color="$color" />
        <Text mt="$3" px="$5" text="center" color="$textMuted">
          {message}
        </Text>
        {note === undefined ? null : <SaidThatItTakesLong />}
        <Reveal open={note !== undefined}>
          <Text mt="$2" px="$5" text="center" color="$textMuted">
            {note}
          </Text>
          {onRetry ? (
            <View mt="$3" items="center">
              <RetryButton onRetry={onRetry} />
            </View>
          ) : null}
        </Reveal>
      </FadeIn>
    </Spoken>
  );
}

type EmptyStateProps = MessageProps & {
  readonly isPage?: boolean;
  readonly children?: ReactNode;
};

export function EmptyState({ picture, title, message, isPage = false, children }: EmptyStateProps) {
  return (
    <Centered>
      {picture}
      <Title ofPage={isPage}>{title}</Title>
      <Message>{message}</Message>
      {children}
    </Centered>
  );
}

type ErrorStateProps = MessageProps & RetryProps & { readonly children?: ReactNode };

export function ErrorState({ picture, title, message, onRetry, children }: ErrorStateProps) {
  useSaidFailure();
  return (
    <Centered>
      {picture}
      <Spoken role="alert" self="stretch" gap="$2" items="center">
        <Title danger>{title}</Title>
        <Message>{message}</Message>
      </Spoken>
      <RetryButton onRetry={onRetry} />
      {children}
    </Centered>
  );
}

type OfflineStateProps = MessageProps & RetryProps & { readonly children?: ReactNode };

export function OfflineState({ picture, title, message, onRetry, children }: OfflineStateProps) {
  useSaidFailure();
  return (
    <Centered>
      {picture}
      <Spoken role="alert" self="stretch" gap="$2" items="center">
        <Title>{title}</Title>
        <Message>{message}</Message>
      </Spoken>
      {children}
      <RetryButton onRetry={onRetry} />
    </Centered>
  );
}

export function StaleNotice({ message, onRetry }: { readonly message: string } & RetryProps) {
  useSaidFailure();
  return (
    <Spoken
      role="alert"
      flexDirection="row"
      items="center"
      justify="space-between"
      gap="$3"
      px="$4"
      py="$2"
      bg="$field"
    >
      <Text flex={1} minW={0} fontSize="$2" color="$color">
        {message}
      </Text>
      <RetryButton onRetry={onRetry} />
    </Spoken>
  );
}
