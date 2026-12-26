"use client";

import { FinanceReport } from "@/components/FinanceReport";
import { useAdminSession } from "@/lib/useAdminSession";

export function ReportsAdmin() {
  return useAdminSession() && <FinanceReport role="admin" />;
}
