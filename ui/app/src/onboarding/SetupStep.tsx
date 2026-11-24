import { useState } from "react";
import type { SiteSummary } from "@pressroom/bridge";
import { OfflineNote, useOnline } from "../sync";
import type { RepoChoice } from "./RepositoryStep";

export interface SetupValues {
  name: string;
  branch: string;
  root: string;
  /** The deployed site's address; "" = not given. */
  liveUrl: string;
}

const nameOf = (label: string) =>
  label
    .replace(/\.git$/, "")
    .split("/")
    .filter(Boolean)
    .pop() ?? label;
const sameRepo = (a: string, b: string) =>
  a.replace(/\.git$/, "").toLowerCase() === b.replace(/\.git$/, "").toLowerCase();

export interface SetupStepProps {
  choice: RepoChoice;
  sites: SiteSummary[];
  initial?: SetupValues;
  onBack(): void;
  onAdd(values: SetupValues): void;
}

/** Name the site, check the branch and, for a repository with several projects, say which folder. */
export function SetupStep({ choice, sites, initial, onBack, onAdd }: SetupStepProps) {
  const online = useOnline();
  const [name, setName] = useState(initial?.name ?? nameOf(choice.label));
  const [branch, setBranch] = useState(initial?.branch ?? choice.defaultBranch);
  const [folder, setFolder] = useState(!!initial?.root);
  const [root, setRoot] = useState(initial?.root ?? "");
  const [live, setLive] = useState(initial?.liveUrl ?? "");
  const liveBad = !!live.trim() && !/^https?:\/\/[^\s/]+/.test(live.trim());
  const here = sites.filter((s) => sameRepo(s.repoUrl, choice.cloneUrl));
  const cleanRoot = folder ? root.trim().replace(/^\/+|\/+$/g, "") : "";
  const taken = here.some((s) => (s.root ?? "") === cleanRoot);
  const folderEmpty = folder && !cleanRoot;
  const can = online && !!name.trim() && !taken && !folderEmpty && !liveBad;

  return (
    <form
      className="as-step"
      aria-labelledby="as-setup-title"
      onSubmit={(e) => {
        e.preventDefault();
        if (can) onAdd({ name: name.trim(), branch, root: cleanRoot, liveUrl: live.trim() });
      }}
    >
      <h1 id="as-setup-title" tabIndex={-1} className="as-focus">
        Name your site
      </h1>
      <p className="as-who">
        <span>{choice.label}</span>
        <button type="button" className="pr-link" onClick={onBack}>
          Change
        </button>
      </p>
      {choice.readOnly && (
        <div className="as-note as-note-a" role="note">
          <span>
            <strong>You can read this repository but not publish to it.</strong> You can still add
            it, browse and write drafts on this device.
          </span>
        </div>
      )}
      <label className="pr-field">
        <span>Name</span>
        <input value={name} onChange={(e) => setName(e.target.value)} autoFocus />
      </label>
      <label className="pr-field">
        <span>Live address (optional)</span>
        <input
          value={live}
          onChange={(e) => setLive(e.target.value)}
          placeholder="https://example.com"
          spellCheck={false}
          inputMode="url"
        />
        <small className="pr-muted">
          Where the site is deployed. Its icon is shown in your site list.
        </small>
      </label>
      {liveBad && (
        <p role="alert" className="as-bad">
          The live address must start with https:// or http://.
        </p>
      )}
      <div className="as-row2">
        <label className="pr-field">
          <span>Publish to</span>
          <select value={branch} onChange={(e) => setBranch(e.target.value)}>
            {choice.branches.map((b) => (
              <option key={b} value={b}>
                {b}
                {b === choice.defaultBranch ? " (default)" : ""}
              </option>
            ))}
          </select>
        </label>
      </div>
      <label className="as-option">
        <input type="checkbox" checked={folder} onChange={(e) => setFolder(e.target.checked)} />
        <span>
          <strong>The site is one folder of this repository</strong>
          <small>For a repository that holds several projects.</small>
        </span>
      </label>
      {folder && (
        <div className="as-folder">
          <label className="pr-field">
            <span>Folder</span>
            <input
              value={root}
              onChange={(e) => setRoot(e.target.value)}
              placeholder="apps/blog"
              spellCheck={false}
              autoFocus
              aria-describedby="as-folder-note"
            />
          </label>
          <small id="as-folder-note" className="pr-muted">
            This can't be changed later. To use another folder, add the site again.
          </small>
        </div>
      )}
      {here.length > 0 && (
        <p className="as-chips">
          Already added from this repository:
          {here.map((s) => (
            <span key={s.id} className="as-chip">
              {s.root || "whole repository"}
            </span>
          ))}
        </p>
      )}
      {taken && (
        <p role="alert" className="as-bad">
          {cleanRoot
            ? `The folder ${cleanRoot} is already a site on this device.`
            : "This repository is already added. Choose a folder to add another site from it."}
        </p>
      )}
      <OfflineNote online={online} needs="Adding a site" />
      <div className="as-actions as-split">
        <small>Adding downloads a copy. Nothing in the repository changes.</small>
        <span>
          <button type="button" onClick={onBack}>
            Back
          </button>
          <button type="submit" className="pr-primary" disabled={!can}>
            Add site <kbd>↵</kbd>
          </button>
        </span>
      </div>
    </form>
  );
}
