import { shownOnTop } from '../components/on-top';
import { leastTime } from './least-time';

type ToastTone = 'done' | 'info' | 'warning' | 'error';

export type ToastRequest = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: ToastTone;
  readonly action?: {
    readonly label: string;
    readonly onPress: () => void;
    readonly onMissed?: () => void;
  };
};

export type ShownToast = ToastRequest & {
  readonly id: number;
  readonly moved: boolean;
  readonly atTop: boolean;
};

export const timeToAct = 5_000;
const shownFor = { done: 2_500, info: 2_500, warning: 6_000, error: 6_000 } as const;

const toasts = shownOnTop<ShownToast>(
  (toast) => ({ ...toast, moved: true }),
  (toast) => toast.action?.onMissed?.(),
);
let shownSoFar = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

export const useToastOnTop = toasts.useOnTop;

function takeAway(): ShownToast | undefined {
  const toast = toasts.shown();
  clearTimeout(timer);
  toasts.show(undefined);
  return toast;
}

export function hideToast(): void {
  takeAway()?.action?.onMissed?.();
}

export function pressToast(): void {
  takeAway()?.action?.onPress();
}

export function holdToast(): void {
  clearTimeout(timer);
}

export function countToastDown(): void {
  const toast = toasts.shown();
  clearTimeout(timer);
  if (!toast) return;
  const usual = toast.action ? timeToAct : shownFor[toast.tone ?? 'done'];
  timer = setTimeout(hideToast, Math.max(usual, leastTime()));
}

export function keepToastAtTop(): void {
  const toast = toasts.shown();
  if (toast && !toast.atTop) toasts.show({ ...toast, atTop: true });
}

export function showToast(request: ToastRequest): () => void {
  hideToast();
  shownSoFar += 1;
  const id = shownSoFar;
  toasts.show({ ...request, id, moved: false, atTop: false });
  countToastDown();
  return () => {
    if (toasts.shown()?.id === id) takeAway();
  };
}
