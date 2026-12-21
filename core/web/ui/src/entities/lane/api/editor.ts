import { request } from '@/shared/api';
import type { LaneEditor, LaneFile } from '../model/editor';

const enc = encodeURIComponent;
const base = (repo: string) => `/api/repos/${enc(repo)}/lane-editor`;
const lane = (repo: string, id: string) => `${base(repo)}/lanes/${enc(id)}`;
const send = (method: string, path: string, body?: unknown) =>
  request<LaneEditor>(path, { method, body: body === undefined ? undefined : JSON.stringify(body) });

// Lanes are named by id, never by path. Every write answers the editor as it
// reads now, or throws with the server's message (the status says 400, 404, 409).
export const fetchLaneEditor = (repo: string) => request<LaneEditor>(base(repo));
export const addLane = (repo: string, id: string) => send('POST', `${base(repo)}/lanes`, { id });
export const removeLane = (repo: string, id: string) => send('DELETE', lane(repo, id));
export const moveLane = (repo: string, id: string, delta: -1 | 1) => send('POST', `${lane(repo, id)}/move`, { delta });
export const publishLane = (repo: string, id: string) => send('POST', `${lane(repo, id)}/publish`);
export const refreshLane = (repo: string, id: string) => send('POST', `${lane(repo, id)}/refresh`);
export const adoptLane = (repo: string, folder: string, id: string, overwrite: boolean) =>
  send('POST', `${base(repo)}/adopt`, { folder, id, overwrite });
export const fetchLaneFile = (repo: string, id: string) => request<LaneFile>(`${lane(repo, id)}/file`);
export const saveLaneFile = (repo: string, id: string, content: string, version: string) =>
  send('PUT', `${lane(repo, id)}/file`, { content, version });
export const newLane = (repo: string, content: string) => send('POST', `${base(repo)}/new`, { content });
