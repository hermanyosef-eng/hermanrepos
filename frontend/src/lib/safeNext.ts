/** Hanya path internal: cegah open redirect lewat ?next=//situs-lain.com */
export const safeNext = (next: unknown): string | undefined => (typeof next === "string" && /^\/(?![/\\])/.test(next) ? next : undefined);
