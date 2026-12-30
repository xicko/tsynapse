export const speaksOnTheDevice = () => {
  const voice = { name: 'Example', lang: 'en-US', localService: true, default: true };
  const speech = Object.assign(new EventTarget(), {
    getVoices: () => [voice],
    speak: () => undefined,
    cancel: () => undefined,
  });
  Object.defineProperty(globalThis, 'speechSynthesis', { value: speech });
  Object.defineProperty(globalThis, 'SpeechSynthesisUtterance', { value: class {} });
};
