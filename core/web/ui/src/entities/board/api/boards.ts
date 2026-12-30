import { request } from '@/shared/api';
import type { Board } from '../model/types';

export const fetchBoards = () => request<Board[]>('/api/boards');
