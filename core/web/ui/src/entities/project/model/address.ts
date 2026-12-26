// The project shown stands in the address as ?project=<key>, so a reload and a
// shared link open the same one.
export const projectIn = (search: string) => new URLSearchParams(search).get('project') ?? '';

// search with the project in front of what else it holds.
export function withProject(search: string, key: string): string {
  const p = new URLSearchParams(search);
  p.delete('project');
  return `?${new URLSearchParams([['project', key], ...p])}`;
}

export const projectHref = (path: string, key: string) => path + withProject('', key);
