import type { ErrorBoundaryProps } from 'expo-router';
import { Component, type ComponentType, type ReactNode } from 'react';

type Props = {
  readonly instead: ComponentType<ErrorBoundaryProps>;
  readonly children: ReactNode;
};
type State = { readonly error: Error | undefined };

export class Guard extends Component<Props, State> {
  override state: State = { error: undefined };

  static getDerivedStateFromError(thrown: unknown): State {
    return { error: thrown instanceof Error ? thrown : new Error(String(thrown)) };
  }

  private readonly retry = () => {
    this.setState({ error: undefined });
    return Promise.resolve();
  };

  override render() {
    const { error } = this.state;
    const { instead: Instead, children } = this.props;
    return error ? <Instead error={error} retry={this.retry} /> : children;
  }
}
