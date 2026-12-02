import { useState } from "react";
import { errorText, type Account, type Bridge } from "@omasiv/bridge";
import { TextField } from "@omasiv/components";
import { AddDialog, AddMore, AddStep } from "./AddDialog";

/**
 * A git host signed in with an access token: Bitbucket, Codeberg, a self-hosted GitLab or Gitea.
 * Add mode takes the host address and the token. Replace mode (`account` set) changes only the
 * token of an account already here, e.g. after it expired; its sites stay as they are.
 */
export function TokenHostDialog({
  bridge,
  open,
  account,
  onClose,
  onSaved,
}: {
  bridge: Bridge;
  open: boolean;
  /** Set to replace this account's token; absent to add a new host. */
  account?: Account;
  onClose(): void;
  onSaved(account: Account): void;
}) {
  const [host, setHost] = useState("");
  const [token, setToken] = useState("");
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const replacing = account !== undefined;
  const ready = replacing ? !!token.trim() : !!host.trim() && !!token.trim();

  const reset = () => {
    setHost("");
    setToken("");
    setName("");
    setError("");
  };
  const close = () => {
    reset();
    onClose();
  };

  const save = async () => {
    setBusy(true);
    setError("");
    try {
      // The token stays in the form if saving fails, so a wrong host doesn't cost a paste.
      if (account) {
        await bridge.setAccountToken(account.id, token);
        onSaved(account);
      } else {
        const added = await bridge.addAccount({
          host: host.trim(),
          token,
          label: name.trim() || undefined,
        });
        onSaved(added);
      }
      reset();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <AddDialog
      open={open}
      title={replacing ? `Replace the token for ${account.label}` : "Add a git host with a token"}
      description={
        replacing
          ? "The account and its sites stay as they are. Create a new token on the host first."
          : "Bitbucket, Codeberg, or a self-hosted GitLab or Gitea. Create an access token there, then paste it here."
      }
      primaryLabel={busy ? "Checking the token…" : replacing ? "Replace token" : "Add account"}
      primaryDisabled={!ready}
      needs="Checking the token"
      busy={busy}
      error={error || undefined}
      footNote="The token is kept in the keychain on this device."
      onSubmit={() => void save()}
      onClose={close}
    >
      {replacing ? (
        <AddStep n={1} title="Paste the new token" done={!!token.trim()}>
          <TextField
            label={`${account.label} token`}
            type="password"
            value={token}
            onChange={setToken}
            input={{ autoComplete: "off" }}
          />
        </AddStep>
      ) : (
        <>
          <AddStep n={1} title="Where the host is" done={!!host.trim()}>
            <TextField
              label="Host"
              value={host}
              onChange={setHost}
              placeholder="e.g. bitbucket.org or git.example.com"
              help="The host name, or any address on it."
              input={{ autoComplete: "off" }}
            />
          </AddStep>
          <AddStep n={2} title="Paste an access token" done={!!token.trim()}>
            <TextField
              label="Access token"
              type="password"
              value={token}
              onChange={setToken}
              help="Stored in the keychain. It is never shown again."
              input={{ autoComplete: "off" }}
            />
          </AddStep>
          <AddMore summary="Name">
            <TextField
              label="Name"
              value={name}
              onChange={setName}
              placeholder="e.g. Work"
              help="Shown in Git hosts. Leave empty to use the account's name."
              input={{ autoComplete: "off" }}
            />
          </AddMore>
        </>
      )}
    </AddDialog>
  );
}
