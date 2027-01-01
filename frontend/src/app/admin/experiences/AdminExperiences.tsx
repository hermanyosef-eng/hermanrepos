"use client";

import { ExperienceManager } from "@/components/ExperienceManager";
import { useAdminSession } from "@/lib/useAdminSession";

export function AdminExperiences() {
  return useAdminSession() && <ExperienceManager admin />;
}
