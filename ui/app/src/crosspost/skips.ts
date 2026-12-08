/** The entry's cross-post skips: `crosspost: {bluesky: false}` (ADR 0056). */
export const skipsOf = (fields: Record<string, unknown>): Record<string, unknown> =>
  typeof fields.crosspost === "object" && fields.crosspost !== null
    ? (fields.crosspost as Record<string, unknown>)
    : {};
