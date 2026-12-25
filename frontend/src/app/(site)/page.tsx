import { useTranslations } from "next-intl";
import { HomeSearch } from "@/components/HomeSearch";
import { MetroGrid } from "@/components/MetroGrid";
import { api } from "@/lib/api";
import type { Category, Highlight, LandingTile } from "@/lib/types";

// Isi grid diatur admin, jadi dirender per request.
export const dynamic = "force-dynamic";

export default async function LandingPage() {
  const [tiles, highlights, categories] = await Promise.all([
    api<LandingTile[]>("/landing/tiles").catch(() => null),
    api<Highlight[]>("/highlights").catch(() => []),
    api<Category[]>("/categories").catch(() => []),
  ]);
  return (
    <HomeSearch categories={categories}>
      <MetroGrid tiles={tiles ?? []} highlights={highlights} />
      {tiles === null && (
        <p role="status" className="glass-panel mt-4 p-5">
          <LoadFailed />
        </p>
      )}
    </HomeSearch>
  );
}

function LoadFailed() {
  return useTranslations("landing")("failed");
}
