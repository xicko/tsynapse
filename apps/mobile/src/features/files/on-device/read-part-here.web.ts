type Read = (address: string, begin: number, end: number) => Promise<ArrayBuffer>;

export const readPartHere: Read = () => Promise.resolve(new ArrayBuffer(0));
