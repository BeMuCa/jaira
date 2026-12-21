// Every request of the Epics view names its repository: the page serves all of
// them from one address, so there is no "the repo" to leave out.
export const repoApi = (repo: string, path: string) => `/api/repos/${encodeURIComponent(repo)}${path}`;
