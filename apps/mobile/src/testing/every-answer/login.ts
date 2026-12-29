import type { AgentMcpLogin } from '@tsynapse/api';

export const answersOfLogin = {
  '/agent-mcp-logins': {
    id: '0199f1c2-0000-7000-8000-000000000001',
    address: 'https://login.example.com/authorize?client_id=example&state=example',
    host: 'login.example.com',
  } satisfies AgentMcpLogin,
};
