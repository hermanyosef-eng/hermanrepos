/** Alasan area admin tertutup untuk co_admin, dan halaman untuk menyelesaikannya. Kodenya dari auth-service. */
export const GATE_PAGES = {
  PASSWORD_CHANGE_REQUIRED: "/admin/force-password-change",
  KYC_REQUIRED: "/admin/verify-identity",
} as const;

export type AdminGate = keyof typeof GATE_PAGES;

export const isGate = (code: string | null | undefined): code is AdminGate => !!code && code in GATE_PAGES;

/** Dikirim lib/api.ts saat backend menolak karena salah satu alasan di atas, misalnya password habis ketika halamannya terbuka. */
export const GATE_EVENT = "lockinspace:admin-gate";
