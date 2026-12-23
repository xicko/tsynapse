const controls = /[\x00-\x08\x0b-\x1f\x7f-\x9f]/g;

export const isEnter = (text: string) => /^(?:\r\n?|\n)$/.test(text);

export function withoutControls(text: string): string {
  return text.replace(controls, '');
}

export function mayRun(text: string): boolean {
  return !isEnter(text) && (text.includes('\n') || withoutControls(text) !== text);
}
