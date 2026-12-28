import { repoApi, request } from '@/shared/api';

// What is open about the person's name: none set on this computer ("name"),
// somebody on this board has it ("taken"), or they go by another one here
// ("rename"); "" for nothing.
export type NameQuestion = { ask: '' | 'name' | 'taken' | 'rename'; name: string; here: string; suggested: string };
export type NameAnswer = { do: 'set' | 'join' | 'here' | 'rename' | 'keep'; name?: string };

export const fetchName = (repo: string) => request<NameQuestion>(repoApi(repo, '/name'));

// Answers with what is open afterwards.
export const answerName = (repo: string, answer: NameAnswer) =>
  request<NameQuestion>(repoApi(repo, '/name'), { method: 'POST', body: JSON.stringify(answer) });
