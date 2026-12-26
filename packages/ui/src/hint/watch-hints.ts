export const hintName = 'data-hint';
export const cutHintName = 'data-hint-when-cut';

const waits = 450;
const staysReady = 400;
const atOnce = { capture: true, passive: true } as const;

export type Hint = { readonly text: string; readonly beside: DOMRect };

function carrierOf(target: EventTarget | null): HTMLElement | undefined {
  if (!(target instanceof Element)) return undefined;
  return target.closest<HTMLElement>(`[${hintName}],[${cutHintName}]`) ?? undefined;
}

function isCut(carrier: HTMLElement): boolean {
  const first = carrier.firstElementChild;
  return first !== null && first.scrollWidth > first.clientWidth;
}

function hintOf(carrier: HTMLElement): Hint | undefined {
  const whole = isCut(carrier) ? carrier.getAttribute(cutHintName) : null;
  const text = carrier.getAttribute(hintName) ?? whole;
  return text && carrier.isConnected
    ? { text, beside: carrier.getBoundingClientRect() }
    : undefined;
}

export function watchHints(show: (hint: Hint | undefined) => void): () => void {
  const endings: (() => void)[] = [];
  let carrier: HTMLElement | undefined;
  let pressed: HTMLElement | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let isShown = false;
  let endedAt = -staysReady;

  const appear = () => {
    const hint = carrier && hintOf(carrier);
    isShown = hint !== undefined;
    show(hint);
  };
  const leave = () => {
    clearTimeout(timer);
    carrier = undefined;
    if (!isShown) return;
    isShown = false;
    endedAt = performance.now();
    show(undefined);
  };
  const come = (next: HTMLElement | undefined, at: 'once' | 'soon') => {
    if (next === carrier) return;
    leave();
    if (!next) return;
    carrier = next;
    const isReady = performance.now() - endedAt < staysReady;
    timer = setTimeout(appear, at === 'once' || isReady ? 0 : waits);
  };

  const listen = <Name extends keyof DocumentEventMap>(
    name: Name,
    hear: (event: DocumentEventMap[Name]) => void,
  ) => {
    document.addEventListener(name, hear, atOnce);
    endings.push(() => document.removeEventListener(name, hear, atOnce));
  };

  listen('pointerover', ({ target, pointerType }) => {
    const next = carrierOf(target);
    if (pressed && next === pressed) return;
    pressed = undefined;
    if (pointerType === 'mouse') come(next, 'soon');
  });
  listen('focusin', ({ target }) => {
    const focused = carrierOf(target);
    if (focused?.matches(':focus-visible')) come(focused, 'once');
  });
  listen('focusout', leave);
  listen('pointerdown', ({ target }) => {
    pressed = carrierOf(target);
    leave();
  });
  listen('keydown', leave);
  listen('scroll', leave);
  document.documentElement.addEventListener('pointerleave', leave);
  window.addEventListener('blur', leave);

  return () => {
    for (const end of endings) end();
    document.documentElement.removeEventListener('pointerleave', leave);
    window.removeEventListener('blur', leave);
    leave();
  };
}
