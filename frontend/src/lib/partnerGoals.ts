/** Jalur mitra di /become-a-partner. Terpisah dari komponennya supaya halaman server bisa memeriksa ?role=. */
export const PARTNER_GOAL_IDS = ["space", "event", "experience", "talent"] as const;

export type PartnerGoal = (typeof PARTNER_GOAL_IDS)[number];

export const isPartnerGoal = (value: unknown): value is PartnerGoal => PARTNER_GOAL_IDS.some((id) => id === value);
