// What GET /api/repos/{repo}/release answers.
export interface Change {
  text: string;
  important?: boolean; // a '- !' line: the reader must act on it
}

export interface ReleaseVersion {
  version: string;
  changes: Change[];
}

export interface ReleaseInfo {
  current: string;
  latest?: string; // only when newer than current
  since?: string; // the version the unread notes start after
  unread: number; // versions from the top of notes nobody read yet
  notes: ReleaseVersion[]; // newest first
}
