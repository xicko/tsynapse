import type { ReactNode } from 'react';
import { Spinner, View, XStack } from 'tamagui';
import { Button } from './button';
import { FadeIn } from './fade-in';
import { Reveal } from './reveal';
import { useSaidFailure } from './said-failures';
import { Text } from './text';

const shortWait = 200;

type RetryProps = {
  readonly onRetry?: (() => void) | undefined;
};

type MessageProps = {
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

function Title({ children, danger = false }: { readonly children: string; danger?: boolean }) {
  return (
    <Text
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
  return (
    <Button shrink={0} onPress={onRetry}>
      Retry
    </Button>
  );
}

type LoadingStateProps = { readonly message: string; readonly note?: string | undefined };

export function LoadingState({ message, note }: LoadingStateProps) {
  return (
    <View flex={1} justify="center" items="center" aria-busy role="status">
      <FadeIn after={shortWait}>
        <Spinner aria-hidden size="large" color="$color" />
        <Text mt="$3" px="$5" text="center" color="$textMuted">
          {message}
        </Text>
        <Reveal open={note !== undefined}>
          <Text mt="$2" px="$5" text="center" color="$textMuted">
            {note}
          </Text>
        </Reveal>
      </FadeIn>
    </View>
  );
}

export function EmptyState({
  title,
  message,
  children,
}: MessageProps & { readonly children?: ReactNode }) {
  return (
    <Centered>
      <Title>{title}</Title>
      <Message>{message}</Message>
      {children}
    </Centered>
  );
}

type ErrorStateProps = MessageProps & RetryProps & { readonly children?: ReactNode };

export function ErrorState({ title, message, onRetry, children }: ErrorStateProps) {
  useSaidFailure();
  return (
    <Centered>
      <View role="alert" self="stretch" gap="$2" items="center">
        <Title danger>{title}</Title>
        <Message>{message}</Message>
      </View>
      <RetryButton onRetry={onRetry} />
      {children}
    </Centered>
  );
}

type OfflineStateProps = MessageProps & RetryProps & { readonly children?: ReactNode };

export function OfflineState({ title, message, onRetry, children }: OfflineStateProps) {
  useSaidFailure();
  return (
    <Centered>
      <View role="alert" self="stretch" gap="$2" items="center">
        <Title>{title}</Title>
        <Message>{message}</Message>
      </View>
      {children}
      <RetryButton onRetry={onRetry} />
    </Centered>
  );
}

export function StaleNotice({ message, onRetry }: { readonly message: string } & RetryProps) {
  useSaidFailure();
  return (
    <XStack
      role="alert"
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
    </XStack>
  );
}
