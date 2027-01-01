const onApple = () => /mac|iphone|ipad/i.test(navigator.userAgent);
const inDesktopApp = () => 'isTauri' in globalThis;

export const ctrlJIsFree = (): boolean => onApple() || inDesktopApp();

export function beginLine(): void {
  document.execCommand('insertText', false, '\n');
}
