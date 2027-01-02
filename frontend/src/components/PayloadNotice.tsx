import { getTranslations } from "next-intl/server";

/** Di CMS_PROVIDER=payload, isi tertentu diedit di admin Payload; editor di sini hanya menjadi cadangan. */
export async function PayloadNotice() {
  if (process.env.CMS_PROVIDER !== "payload") return null;
  const t = await getTranslations("cmsNotice");
  const url = process.env.NEXT_PUBLIC_PAYLOAD_URL || "http://localhost:8086";
  return (
    <p role="note" className="glass-panel mb-4 p-4">
      {t("body")}{" "}
      <a href={`${url}/admin`} target="_blank" rel="noopener noreferrer" className="font-semibold underline underline-offset-4">
        {t("open")}
      </a>
    </p>
  );
}
