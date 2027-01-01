"use client";

import { EventManager } from "@/components/EventManager";
import { useAdminSession } from "@/lib/useAdminSession";

export function AdminEvents() {
  return useAdminSession() && <EventManager admin />;
}
