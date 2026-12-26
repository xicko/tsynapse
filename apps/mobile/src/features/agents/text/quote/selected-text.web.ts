export const selectedText = (): string => window.getSelection()?.toString().trim() ?? '';
