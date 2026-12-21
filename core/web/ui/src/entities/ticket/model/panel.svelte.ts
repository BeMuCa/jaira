import type { FullTicket } from './full';
import { fetchFull } from '../api/full';
import { createLoader, emptyPanel, type PanelState } from './loader';

// The one reactive copy of the open ticket.
export const panel = $state<PanelState>({ ...emptyPanel });

const loader = createLoader(fetchFull, (s) => Object.assign(panel, s));

export const loadPanel = (repo: string, id: string) => loader.load(repo, id);
export const putPanel = (repo: string, ticket: FullTicket) => loader.put(repo, ticket);
