export const COMMUNITY_CATEGORIES = ["photography", "music", "craft", "dance", "podcast", "other"] as const;
export const COMMUNITY_PLATFORMS = ["whatsapp", "discord", "slack", "telegram", "other"] as const;
export const MIN_MEMBERS = 2;

export type CommunityStatus = "DRAFT" | "PENDING_APPROVAL" | "APPROVED" | "REJECTED";

export interface Community {
  id: string;
  slug: string;
  name: string;
  description: string;
  city: string;
  category: (typeof COMMUNITY_CATEGORIES)[number];
  cover_image_url: string;
  invite_url: string;
  platform: (typeof COMMUNITY_PLATFORMS)[number];
  member_count: number;
  /** Foto beberapa anggota. Tanpa nama. */
  faces?: { initials: string; avatar_url: string | null }[];
}

export type CommunityRole = "FOUNDER" | "LEADER" | "MEMBER";

/** Pendiri dan leader mengelola komunitas. */
export const leads = (role?: string) => role === "FOUNDER" || role === "LEADER";

export interface Membership {
  community_id: string;
  status: "" | "PENDING" | "APPROVED" | "REJECTED";
  role: CommunityRole | "";
  /** Hanya terisi untuk anggota yang disetujui. */
  invite_url?: string;
  platform?: Community["platform"];
}

export interface JoinRequest {
  user_id: string;
  name: string;
  avatar_url: string | null;
  join_message: string;
  requested_at: string;
}

export interface Integrations {
  webhook_platform: "NONE" | "DISCORD" | "SLACK";
  external_webhook_url: string;
  platform: Community["platform"];
  channel_url: string;
}

export interface CommunityListing {
  kind: "event" | "experience";
  title: string;
  slug: string;
  status: string;
}

export interface GroupThread {
  id: string;
  title: string;
  type: "GROUP_CHAT" | "JOIN_REQUEST" | "ANNOUNCEMENT";
  can_post: boolean;
}

export interface GroupMessage {
  id: string;
  sender_id: string;
  sender_name: string;
  avatar_url: string | null;
  body: string;
  created_at: string;
}

export interface MyCommunity extends Community {
  status: CommunityStatus;
  rejection_reason: string;
  role: CommunityRole;
  invite_code?: string;
  members?: { id: string; user_id: string; name: string; avatar_url: string | null; role: CommunityRole }[];
}

export interface AdminCommunity extends Community {
  status: CommunityStatus;
  rejection_reason: string;
  leader_name: string;
  leader_email: string;
}

export interface CommunityList {
  communities: Community[];
  cities: string[];
  total_pages: number;
}
