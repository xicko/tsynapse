const typing = 'input, textarea, select, [contenteditable], .xterm';
const covers = '[aria-modal=true], [role=dialog], [role=menu]';

export const isTyping = (target: EventTarget | null) =>
  target instanceof Element && target.closest(typing) !== null;

export const isCovered = () => document.querySelector(covers) !== null;
