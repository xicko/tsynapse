import { shownOnTop } from '../components/on-top';

type ToastTone = 'done' | 'info' | 'warning' | 'error';

export type ToastRequest = {
  readonly title: string;
  readonly message?: string | undefined;
  readonly tone?: ToastTone;
  readonly action?: { readonly label: string; readonly onPress: () => void };
};

export type ShownToast = ToastRequest & {
  readonly id: number;
  readonly moved: boolean;
  readonly atTop: boolean;
};

export const timeToAct = 5_000;
const shownFor = { done: 2_500, info: 2_500, warning: 6_000, error: 6_000 } as const;

const toasts = shownOnTop<ShownToast>((toast) => ({ ...toast, moved: true }));
let shownSoFar = 0;
let timer: ReturnType<typeof setTimeout> | undefined;

export const useToastOnTop = toasts.useOnTop;

export function hideToast(): void {
  clearTimeout(timer);
  toasts.show(undefined);
}

export function keepToastAtTop(): void {
  const toast = toasts.shown();
  if (toast && !toast.atTop) toasts.show({ ...toast, atTop: true });
}

export function showToast(request: ToastRequest): () => void {
  clearTimeout(timer);
  timer = setTimeout(hideToast, request.action ? timeToAct : shownFor[request.tone ?? 'done']);
  shownSoFar += 1;
  const id = shownSoFar;
  toasts.show({ ...request, id, moved: false, atTop: false });
  return () => {
    if (toasts.shown()?.id === id) hideToast();
  };
}
