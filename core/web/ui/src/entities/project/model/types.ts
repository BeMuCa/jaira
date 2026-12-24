// GET /api/projects.
export interface Project {
  key: string;
  name: string;
  // How many tickets wait there for the person; problem: why it may be more.
  waiting: number;
  problem?: string;
  // Why the project cannot be shown.
  error?: string;
}
// start is the key of the project an address without one opens, '' for none.
export interface Projects { start: string; projects: Project[] }
