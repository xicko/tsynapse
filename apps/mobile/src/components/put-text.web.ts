import copy from 'copy-to-clipboard';

export const putText = (text: string): Promise<boolean> => copy(text);
