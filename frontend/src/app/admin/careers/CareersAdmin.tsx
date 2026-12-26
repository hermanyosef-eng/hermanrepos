"use client";

import { CalendarX2, CircleCheck, EyeOff, LayoutGrid, Plus } from "lucide-react";
import { useTranslations } from "next-intl";
import { useCallback, useState } from "react";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { Pills } from "@/components/Pills";
import { Toggle } from "@/components/Toggle";
import { api } from "@/lib/api";
import { CAREER_BADGE } from "@/lib/careers";
import { useFormat } from "@/lib/format";
import type { AdminCareer } from "@/lib/types";
import { useAdminActions } from "@/lib/useAdminActions";
import { useAdminSession } from "@/lib/useAdminSession";
import { CareerForm } from "./CareerForm";
import { ExtendForm } from "./ExtendForm";

export function CareersAdmin() {
  const session = useAdminSession();
  return session && <Content />;
}

const PATH = "/admin/careers";
const TABS = [
  { value: "active", icon: CircleCheck },
  { value: "expired", icon: CalendarX2 },
  { value: "inactive", icon: EyeOff },
] as const;

type Dialog = { kind: "form"; job?: AdminCareer } | { kind: "extend" | "delete"; job: AdminCareer };

function Content() {
  const t = useTranslations();
  const f = useFormat();
  const [jobs, setJobs] = useState<AdminCareer[] | null>(null);
  const [tab, setTab] = useState("");
  const [dialog, setDialog] = useState<Dialog | null>(null);
  const [busy, setBusy] = useState(false);
  const load = useCallback(async () => setJobs(await api<AdminCareer[]>(PATH)), []);
  const { error, run } = useAdminActions(load);

  async function act(action: () => Promise<unknown>) {
    setBusy(true);
    await run(action);
    setBusy(false);
  }
  const close = () => setDialog(null);
  function saved() {
    close();
    void run();
  }

  const shown = (jobs ?? []).filter((j) => !tab || j.status === tab);
  const count = (status: string) => (jobs ?? []).filter((j) => j.status === status).length;

  return (
    <div className="grid grid-cols-1 gap-5">
      <FormError error={error} />
      {!jobs && !error && <p role="status">{t("admin.loading")}</p>}
      {jobs && (
        <>
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div className="max-w-full min-w-0">
              <Pills
                label={t("careers.filter")}
                items={[
                  { value: "", label: `${t("common.all")} (${jobs.length})`, icon: LayoutGrid },
                  ...TABS.map(({ value, icon }) => ({ value, label: `${t(`banners.status-${value}`)} (${count(value)})`, icon })),
                ]}
                value={tab}
                onChange={setTab}
              />
            </div>
            <button type="button" className="btn gap-2" onClick={() => setDialog({ kind: "form" })}>
              <Plus className="size-5" strokeWidth={1.75} aria-hidden />
              {t("careers.add")}
            </button>
          </div>
          {shown.length === 0 && <p className="glass-panel p-6 sm:p-8">{t(jobs.length ? "careers.emptyTab" : "careers.empty")}</p>}
          <ul className="grid gap-4">
            {shown.map((j) => (
              <li key={j.id} className="glass-panel grid gap-4 p-5 sm:p-6">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="grid min-w-0 flex-1 basis-48 justify-items-start gap-2">
                    <h2 dir="auto" className="wrap-anywhere">
                      {j.title}
                    </h2>
                    <p dir="auto" className="text-sm wrap-anywhere text-zinc-600 dark:text-zinc-300">
                      {[j.department, j.location, t(`careers.type-${j.employment_type}`)].filter(Boolean).join(", ")}
                    </p>
                    <p className="text-sm text-zinc-600 dark:text-zinc-300">
                      {j.expires_at ? t(j.status === "expired" ? "careers.expiredAt" : "careers.validUntil", { date: f.fullTime(j.expires_at) }) : t("careers.noDeadline")}
                    </p>
                    <span className={CAREER_BADGE[j.status]}>{t(`banners.status-${j.status}`)}</span>
                  </div>
                  <Toggle
                    label={t("careers.show", { title: j.title })}
                    on={j.is_active}
                    disabled={busy}
                    onClick={() => void act(() => api(`${PATH}/${j.id}`, { method: "PATCH", body: { is_active: !j.is_active } }))}
                  />
                </div>
                <div className="flex flex-wrap gap-2">
                  {j.status === "expired" && (
                    <button type="button" className="btn" aria-label={t("careers.extendItem", { title: j.title })} onClick={() => setDialog({ kind: "extend", job: j })}>
                      {t("careers.extend")}
                    </button>
                  )}
                  <button type="button" className="btn-quiet" aria-label={t("common.editItem", { name: j.title })} onClick={() => setDialog({ kind: "form", job: j })}>
                    {t("common.edit")}
                  </button>
                  <button type="button" className="btn-quiet text-danger dark:text-danger-soft" aria-label={t("common.deleteItem", { name: j.title })} onClick={() => setDialog({ kind: "delete", job: j })}>
                    {t("common.delete")}
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </>
      )}
      {dialog?.kind === "form" && <CareerForm job={dialog.job} onClose={close} onSaved={saved} />}
      {dialog?.kind === "extend" && <ExtendForm job={dialog.job} onClose={close} onSaved={saved} />}
      {dialog?.kind === "delete" && (
        <Modal title={t("careers.deleteTitle")} onClose={close}>
          <p className="wrap-anywhere">{t("careers.deleteNote", { title: dialog.job.title })}</p>
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={close}>
              {t("common.cancel")}
            </button>
            <button
              type="button"
              className="btn-danger"
              onClick={() => {
                close();
                void act(() => api(`${PATH}/${dialog.job.id}`, { method: "DELETE" }));
              }}
            >
              {t("common.delete")}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}
