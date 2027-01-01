export const COMMUNITY_CATEGORIES = ["photography", "music", "craft", "dance", "podcast", "other"] as const;
export const COMMUNITY_PLATFORMS = ["whatsapp", "discord", "telegram", "other"] as const;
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
}

export interface MyCommunity extends Community {
  status: CommunityStatus;
  rejection_reason: string;
  role: "LEADER" | "MEMBER";
  invite_code?: string;
  members?: { id: string; name: string; role: "LEADER" | "MEMBER" }[];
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
