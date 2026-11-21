import { useState } from "react";
import { Text, View } from "@tamagui/core";
import { Badge } from "@pressroom/components";
import type { FieldDiff, LineOp } from "./review";
import type { ChangeView } from "./review/change";

export const formatSize = (n: number): string =>
  n < 1024
    ? `${n} B`
    : n < 1024 * 1024
      ? `${Math.round(n / 1024)} KB`
      : `${(n / 1024 / 1024).toFixed(1)} MB`;

const KIND = {
  added: { label: "Added", state: "published" },
  changed: { label: "Changed", state: "draft" },
  deleted: { label: "Deleted", state: "error" },
} as const;
export type CardKind = keyof typeof KIND;

const Meta = ({ children }: { children: string }) => (
  <Text fontFamily="body" fontSize={11} color="$muted">
    {children}
  </Text>
);

/** One changed file: kind, name, path and a one-line summary; `children` is the expandable detail. */
export function ChangeCard({
  kind,
  title,
  path,
  summary,
  children,
  open: initial = false,
}: {
  kind: CardKind;
  title: string;
  path: string;
  summary?: string;
  children?: React.ReactNode;
  open?: boolean;
}) {
  const [open, setOpen] = useState(initial);
  const k = KIND[kind];
  return (
    <View
      data-file={path}
      borderWidth={1}
      borderColor="$hair"
      borderRadius="panel"
      overflow="hidden"
    >
      <View flexDirection="row" alignItems="center" gap="2" padding="2.5" flexWrap="wrap">
        <Badge state={k.state}>{k.label}</Badge>
        <Text fontFamily="body" fontSize={13} fontWeight="600" color="$text">
          {title}
        </Text>
        <Text fontFamily="mono" fontSize={11} color="$muted">
          {path}
        </Text>
        {summary && (
          <View marginLeft="auto">
            <Meta>{summary}</Meta>
          </View>
        )}
        {children != null && (
          <View
            render={
              <button
                type="button"
                aria-expanded={open}
                aria-label={`${open ? "Hide" : "Show"} changes to ${title}`}
              />
            }
            onPress={() => setOpen(!open)}
            cursor="pointer"
          >
            <Text fontFamily="body" fontSize={11} color="$accent">
              {open ? "Hide" : "Show"}
            </Text>
          </View>
        )}
      </View>
      {children != null && open && (
        <View borderTopWidth={1} borderTopColor="$line" padding="2.5" gap="2">
          {children}
        </View>
      )}
    </View>
  );
}

const Heading = ({ children }: { children: string }) => (
  <Text fontFamily="body" fontSize={11} fontWeight="600" color="$faint">
    {children}
  </Text>
);

/** Field changes as old → new rows. */
export function FieldDiffView({ fields }: { fields: FieldDiff[] }) {
  if (fields.length === 0) return null;
  return (
    <View gap="1">
      <Heading>Fields</Heading>
      {fields.map((f) => (
        <View
          key={f.key}
          data-field={f.key}
          flexDirection="row"
          gap="2"
          alignItems="baseline"
          flexWrap="wrap"
        >
          <Text fontFamily="body" fontSize={12} fontWeight="600" color="$muted" width={90}>
            {f.key}
          </Text>
          <Text fontFamily="mono" fontSize={11} color="$red" textDecorationLine="line-through">
            {f.before}
          </Text>
          <Text fontFamily="mono" fontSize={11} color="$green">
            {f.after}
          </Text>
        </View>
      ))}
    </View>
  );
}

const MARK = { same: " ", add: "+", del: "−" } as const;

/** Body changes as lines with +/− gutters. */
export const MAX_ROWS = 400;

export function BodyDiffView({ lines: all }: { lines: LineOp[] }) {
  const lines = all.slice(0, MAX_ROWS);
  return (
    <View gap="1">
      <Heading>Body</Heading>
      {lines.length === 0 ? (
        <Meta>No body changes</Meta>
      ) : (
        <View borderRadius={8} backgroundColor="$sunk" paddingVertical="1">
          {lines.map((l, i) =>
            l.kind === "gap" ? (
              <View key={i} data-line="gap" paddingHorizontal="2.5">
                <Meta>{l.text}</Meta>
              </View>
            ) : (
              <View
                key={i}
                data-line={l.kind}
                flexDirection="row"
                gap="2"
                paddingHorizontal="2.5"
                backgroundColor={
                  l.kind === "add" ? "$greenBg" : l.kind === "del" ? "$redBg" : "transparent"
                }
              >
                <Text fontFamily="mono" fontSize={11} color="$muted" width={10} aria-hidden>
                  {MARK[l.kind]}
                </Text>
                <Text fontFamily="mono" fontSize={11} color="$text" flex={1} whiteSpace="pre-wrap">
                  {l.text || " "}
                </Text>
              </View>
            ),
          )}
          {all.length > MAX_ROWS && (
            <View paddingHorizontal="2.5">
              <Meta>{`${all.length - MAX_ROWS} more lines not shown`}</Meta>
            </View>
          )}
        </View>
      )}
    </View>
  );
}

/** The card for a draft's entry: kind, title, path, summary, and its field and body diff. */
export function EntryChangeCard({ view, open }: { view: ChangeView; open?: boolean }) {
  const { entry } = view;
  return (
    <ChangeCard
      kind={view.kind}
      open={open}
      title={
        typeof entry.fields.title === "string" && entry.fields.title
          ? entry.fields.title
          : entry.slug
      }
      path={entry.ref.path}
      summary={view.summary || undefined}
    >
      {view.kind === "deleted" ? (
        <Text fontFamily="body" fontSize={12} color="$muted">
          This entry is deleted from the site when you publish.
        </Text>
      ) : (
        <>
          <FieldDiffView fields={view.fields} />
          <BodyDiffView lines={view.lines} />
        </>
      )}
    </ChangeCard>
  );
}
