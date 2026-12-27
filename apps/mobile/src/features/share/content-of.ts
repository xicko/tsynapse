import { File } from 'expo-file-system';

export const contentOf = (address: string) => new File(address).bytes();
