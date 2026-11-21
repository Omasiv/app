export interface FieldErrorProps {
  /** The id the field names in aria-describedby. */
  id: string;
  messages: string[];
}

/** What is wrong with a field's value, under the field. A polite live region, so a new message is read without stealing focus. */
export function FieldError({ id, messages }: FieldErrorProps) {
  if (messages.length === 0) return null;
  return (
    <div id={id} className="pf-error" aria-live="polite">
      {messages.map((m) => (
        <p key={m} data-field-error className="pf-error-line">
          {m}
        </p>
      ))}
    </div>
  );
}
