// GET /api/projects.
export interface Project {
  key: string;
  name: string;
  // How many tickets wait there for the person, null while that is not known;
  // problem: why it may be more, or is not known.
  waiting: number | null;
  problem?: string;
  // Why the project cannot be shown.
  error?: string;
}
// start is the key of the project an address without one opens, '' for none.
export interface Projects { start: string; projects: Project[] }
