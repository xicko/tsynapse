import { useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';

const leastKeyboard = 120;

function hiddenHeight(): number {
  const { visualViewport, innerHeight } = window;
  return visualViewport ? innerHeight - visualViewport.offsetTop - visualViewport.height : 0;
}

function watchViewport(onChange: () => void): () => void {
  const { visualViewport } = window;
  visualViewport?.addEventListener('resize', onChange);
  visualViewport?.addEventListener('scroll', onChange);
  return () => {
    visualViewport?.removeEventListener('resize', onChange);
    visualViewport?.removeEventListener('scroll', onChange);
  };
}

type KeyboardFrameProps = { readonly mayHide?: number; readonly children: ReactNode };

export function KeyboardFrame({ mayHide = 0, children }: KeyboardFrameProps) {
  const frame = useRef<HTMLDivElement>(null);
  const [covered, setCovered] = useState(0);

  useEffect(
    () =>
      watchViewport(() => {
        const below = window.innerHeight - (frame.current?.getBoundingClientRect().bottom ?? 0);
        setCovered(Math.max(0, Math.round(hiddenHeight() - below - mayHide)));
      }),
    [mayHide],
  );

  return (
    <div
      ref={frame}
      style={{
        display: 'flex',
        flexDirection: 'column',
        flex: 1,
        minHeight: 0,
        boxSizing: 'border-box',
        paddingBottom: covered,
      }}
    >
      {children}
    </div>
  );
}

const isShown = () => hiddenHeight() > leastKeyboard;

export function useKeyboardShown(): boolean {
  return useSyncExternalStore(watchViewport, isShown);
}

export function hideKeyboard() {}
