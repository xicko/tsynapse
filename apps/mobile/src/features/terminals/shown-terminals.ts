type ShowTerminal = (terminalId: string) => void;

let showHere: ShowTerminal | undefined;

export const terminalInPage = () => showHere;

export function showInPage(show: ShowTerminal): () => void {
  showHere = show;
  return () => {
    if (showHere === show) showHere = undefined;
  };
}
