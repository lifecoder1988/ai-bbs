// @status aligned
// Vitest 用的 Node 端 MSW server。
import { setupServer } from 'msw/node';
import { handlers } from './handlers';

export const server = setupServer(...handlers);
