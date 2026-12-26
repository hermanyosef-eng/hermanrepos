import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { Avatar } from "@/components/Avatar";
import { ContactOwnerButton } from "@/components/ContactOwnerButton";
import { LocationCard } from "@/components/LocationCard";
import { OperatingHoursTable } from "@/components/OperatingHoursTable";
import { PublicContact } from "@/components/PublicContact";
import { Rating } from "@/components/Rating";
import { fullAddress } from "@/lib/address";
import { categoryStyle } from "@/lib/categories";
import { useFormat } from "@/lib/format";
import { getSpace } from "@/lib/getSpace";
import type { Space } from "@/lib/types";
import { useCategoryName } from "@/lib/useCategoryName";
import { BookingPicker, BookingUnavailable } from "./BookingPicker";
import { SpaceReviews } from "./SpaceReviews";
import { ViewTracker } from "./ViewTracker";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const space = await getSpace((await params).slug);
  return { title: space.title, description: space.description };
}

export default async function SpacePage({ params }: Props) {
  return <SpaceDetail space={await getSpace((await params).slug)} />;
}

function SpaceDetail({ space }: { space: Space }) {
  const t = useTranslations("space");
  const f = useFormat();
  const categoryName = useCategoryName();
  const video = space.media.find((m) => m.media_type === "VIDEO");
  const images = space.media.filter((m) => m.media_type === "IMAGE");
  return (
    <div className="grid items-start gap-4 lg:grid-cols-[1fr_24rem]">
      <div>
        {video && (
          <video src={video.url} poster={images[0]?.url} controls muted playsInline className="aspect-video w-full rounded-[24px] bg-ink object-cover" />
        )}
        <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-6">
          {images.map((m, i) => (
            <div key={m.url} className={`h-40 overflow-hidden rounded-[24px] ${i === 0 ? "col-span-2 sm:col-span-3" : i === 1 ? "sm:col-span-3" : "sm:col-span-2"}`}>
              <img
                src={m.url}
                alt={t("photoAlt", { number: i + 1, title: space.title })}
                loading="lazy"
                className="size-full object-cover transition-transform duration-500 hover:scale-[1.02] motion-reduce:transform-none"
              />
            </div>
          ))}
        </div>
        <section className="glass-panel mt-4 p-6 sm:p-8">
          <h1>{space.title}</h1>
          <p className="mt-3 flex flex-wrap items-center gap-3 text-zinc-500 dark:text-zinc-400">
            <span className={`badge-shape ${categoryStyle(space.category_slug).tint}`}>{categoryName(space.category_slug, space.category_name)}</span>
            {space.location_city}
            {space.review_count > 0 && (
              <a href="#reviews" className="inline-flex min-h-11 items-center text-ink underline-offset-4 hover:underline dark:text-paper">
                <Rating value={space.avg_rating} count={space.review_count} />
              </a>
            )}
          </p>
          <p dir="auto" className="mt-4 max-w-prose">{space.description}</p>
          <dl className="mt-6 grid max-w-prose grid-cols-[auto_1fr] gap-x-6 gap-y-2">
            <dt className="text-zinc-500 dark:text-zinc-400">{t("area")}</dt>
            <dd>
              <bdi>{f.number(space.area_sqm)} m²</bdi>
            </dd>
            <dt className="text-zinc-500 dark:text-zinc-400">{t("capacity")}</dt>
            <dd>{t("capacityMax", { count: space.max_capacity })}</dd>
            <dt className="text-zinc-500 dark:text-zinc-400">{t("address")}</dt>
            <dd dir="auto">{fullAddress(space)}</dd>
          </dl>
        </section>
        <section className="glass-panel mt-4 flex flex-wrap items-center justify-between gap-4 p-6 empty:hidden sm:px-8">
          {space.owner && (
            <div className="flex min-w-0 items-center gap-4">
              <Avatar name={space.owner.name} url={space.owner.avatar_url} size="md" />
              <div className="min-w-0">
                <p className="text-sm text-zinc-500 dark:text-zinc-400">{t("ownedBy")}</p>
                <h2 dir="auto" className="wrap-anywhere">
                  {space.owner.name}
                </h2>
              </div>
            </div>
          )}
          {space.is_available && (
            <ContactOwnerButton spaceId={space.id} spaceTitle={space.title} ownerId={space.provider_id} returnTo={`/spaces/${space.slug}`} />
          )}
          <PublicContact space={space} />
        </section>
        <div className="mt-4">
          <OperatingHoursTable space={space} />
        </div>
        <LocationCard space={space} />
        <SpaceReviews space={space} />
      </div>
      {space.is_available ? <BookingPicker space={space} /> : <BookingUnavailable space={space} />}
      <ViewTracker slug={space.slug} />
    </div>
  );
}
