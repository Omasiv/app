import { Badge, Button, Checkbox, Kbd, Notice, Select, TextField } from "@omasiv/components";
import { useState } from "react";
import type { SiteSummary } from "@omasiv/bridge";
import { OfflineNote, useOnline } from "../sync";
import { CancelAction } from "./CancelAction";
import type { RepoChoice } from "./RepositoryStep";
import { StepActions } from "./StepActions";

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
      id="as-setup-form"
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
        <Button variant="link" onPress={onBack}>
          Change
        </Button>
      </p>
      {choice.readOnly && (
        <Notice kind="warn">
          <strong>You can read this repository but not publish to it.</strong> You can still add it,
          browse and write drafts on this device.
        </Notice>
      )}
      <TextField label="Name" value={name} onChange={setName} input={{ autoFocus: true }} />
      <TextField
        label="Live address (optional)"
        value={live}
        onChange={setLive}
        placeholder="https://example.com"
        type="url"
        help="Where the site is deployed. Its icon is shown in your site list."
        error={liveBad ? "The live address must start with https:// or http://." : undefined}
        input={{ spellCheck: false }}
      />
      <Select label="Publish to" value={branch} onChange={setBranch}>
        {choice.branches.map((b) => (
          <option key={b} value={b}>
            {b}
            {b === choice.defaultBranch ? " (default)" : ""}
          </option>
        ))}
      </Select>
      <Checkbox
        checked={folder}
        onChange={setFolder}
        label="My site is in a folder"
        description="Choose this when the repository holds more than one project."
      />
      {folder && (
        <TextField
          label="Folder"
          value={root}
          onChange={setRoot}
          placeholder="apps/blog"
          help="This can't be changed later. To use another folder, add the site again."
          input={{ autoFocus: true, spellCheck: false }}
        />
      )}
      {here.length > 0 && (
        <p className="as-chips">
          Already added from this repository:
          {here.map((s) => (
            <Badge key={s.id} state="neutral">
              {s.root || "whole repository"}
            </Badge>
          ))}
        </p>
      )}
      {taken && (
        <Notice kind="error">
          {cleanRoot
            ? `The folder ${cleanRoot} is already a site on this device.`
            : "This repository is already added. Choose a folder to add another site from it."}
        </Notice>
      )}
      <OfflineNote online={online} needs="Adding a site" />
      <p className="as-foot as-note">Adding downloads a copy. Nothing in the repository changes.</p>
      <StepActions className="as-footer">
        <Button onPress={onBack}>Back</Button>
        <span className="as-end">
          <CancelAction />
          <Button type="submit" form="as-setup-form" variant="primary" disabled={!can}>
            Add site <Kbd>↵</Kbd>
          </Button>
        </span>
      </StepActions>
    </form>
  );
}
