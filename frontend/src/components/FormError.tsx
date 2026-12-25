"use client";

import type { ApiError } from "@/lib/api";
import { useErrorText } from "@/lib/errorText";

export function FormError({ error }: { error: ApiError | null }) {
  const text = useErrorText();
  if (!error) return null;
  return (
    <div role="alert" className="rounded-2xl bg-danger/10 p-4 text-rose-800 transition-all duration-300 starting:-translate-y-1 starting:opacity-0 dark:bg-danger-soft/15 dark:text-rose-200">
      <p className="font-semibold">{text.message(error)}</p>
      {error.details.length > 0 && (
        <ul className="mt-1 list-disc ps-5">
          {error.details.map((d) => (
            <li key={d}>{text.detail(d)}</li>
          ))}
        </ul>
      )}
    </div>
  );
}
