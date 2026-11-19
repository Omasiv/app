export interface TermCount {
  value: string;
  count: number;
  entries: string[];
  blocked: string[];
}

export interface TermList {
  rev: string;
  terms: TermCount[];
  incomplete: boolean;
  unreadable: string[];
}

export interface TermEdit {
  collection: string;
  field: string;
  base: string;
  sources: string[];
  target: string;
}
