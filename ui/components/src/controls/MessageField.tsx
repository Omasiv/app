import { styled, Text, View } from "@tamagui/core";
import { Button } from "./Button";

const Frame = styled(View, { name: "MessageField", gap: "1" });

const Area = styled(View, {
  name: "MessageFieldInput",
  minHeight: 64,
  padding: "2",
  borderRadius: 12,
  backgroundColor: "$sunk",
  borderWidth: 1,
  borderColor: "$hair",
  color: "$text",
  fontFamily: "body",
  fontSize: "body",
  outlineWidth: 0,
});

const Hint = styled(Text, {
  name: "MessageFieldHint",
  fontFamily: "body",
  fontSize: 11,
  color: "$muted",
});
const Row = styled(View, {
  flexDirection: "row",
  alignItems: "center",
  justifyContent: "space-between",
  gap: "2",
});

export interface MessageFieldProps {
  value: string;
  onChange(value: string): void;
  /** The message used when this is left empty; also what "Use suggested message" restores. */
  suggested: string;
  /** Accessible name. Defaults to "Commit message". */
  label?: string;
}

const LONG_FIRST_LINE = 72;

/** A commit message box: a suggestion to fall back to, and a note when the first line runs long. */
export function MessageField({
  value,
  onChange,
  suggested,
  label = "Commit message",
}: MessageFieldProps) {
  const first = value.split("\n", 1)[0] ?? "";
  const differs = value.trim() !== "" && value !== suggested && suggested !== "";
  return (
    <Frame>
      <Area
        aria-label={label}
        render={<textarea rows={3} value={value} onChange={(e) => onChange(e.target.value)} />}
      />
      <Row>
        <Hint>
          {first.length > LONG_FIRST_LINE
            ? `The first line is long (${first.length} characters); hosts cut it at about ${LONG_FIRST_LINE}.`
            : value.trim() === "" && suggested
              ? `Leave it empty to use “${suggested}”.`
              : ""}
        </Hint>
        {differs && (
          <Button variant="ghost" onPress={() => onChange(suggested)}>
            Use suggested message
          </Button>
        )}
      </Row>
    </Frame>
  );
}
