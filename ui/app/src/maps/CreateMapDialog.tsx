import { Button, Dialog, Notice, TextArea, TextField } from "@omasiv/components";
import { errorText, type Bridge, type MapCreate, type SiteSummary } from "@omasiv/bridge";
import { useEffect, useState } from "react";
import { ScopePicker } from "./ScopePicker";
import { EMPTY_DRAFT, scopeOf, type ScopeDraft } from "./scopeDraft";
import { MAP_WORDS as W } from "./words";

export interface CreateMapDialogProps {
  bridge: Bridge;
  sites: SiteSummary[];
  open: boolean;
  onClose(): void;
  /** The map is made; open it. */
  onCreated(id: string, title: string): void;
  /** Says why the map is being made here, e.g. that the entry joins it. */
  intro?: string;
}

/** The new-map dialog: a title, a purpose and what discovery scans. */
export function CreateMapDialog({
  bridge,
  sites,
  open,
  onClose,
  onCreated,
  intro,
}: CreateMapDialogProps) {
  const [title, setTitle] = useState("");
  const [purpose, setPurpose] = useState("");
  const [scope, setScope] = useState<ScopeDraft>(EMPTY_DRAFT);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  // Each open starts from a blank form.
  useEffect(() => {
    if (!open) return;
    setTitle("");
    setPurpose("");
    setScope(EMPTY_DRAFT);
    setError("");
    setBusy(false);
  }, [open]);

  const create = async () => {
    const input: MapCreate = {
      title: title.trim(),
      purpose: purpose.trim(),
      scope: scopeOf(scope, []),
    };
    setBusy(true);
    setError("");
    try {
      const map = await bridge.createMap(input);
      // Success navigates away, so busy stays set: only a failure reopens the form.
      onCreated(map.id, map.title);
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title={W.dialogTitle}
      description={W.dialogDescription}
      width={560}
      actions={
        <>
          <Button onPress={onClose}>{W.cancel}</Button>
          <Button variant="primary" disabled={!title.trim() || busy} onPress={() => void create()}>
            {W.createMap}
          </Button>
        </>
      }
    >
      {open && (
        <form
          className="pr-map-form"
          onSubmit={(e) => {
            e.preventDefault();
            if (title.trim() && !busy) void create();
          }}
        >
          {error && <Notice kind="error">{error}</Notice>}
          {intro && <p className="pr-map-intro">{intro}</p>}
          <TextField label={W.titleField} value={title} onChange={setTitle} />
          <TextArea
            label={W.purposeField}
            value={purpose}
            onChange={setPurpose}
            rows={2}
            placeholder={W.purposeHelp}
          />
          <ScopePicker bridge={bridge} sites={sites} value={scope} onChange={setScope} />
        </form>
      )}
    </Dialog>
  );
}
