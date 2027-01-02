import { postgresAdapter } from "@payloadcms/db-postgres";
import { lexicalEditor } from "@payloadcms/richtext-lexical";
import { buildConfig } from "payload";
import sharp from "sharp";
import { Events } from "./collections/Events.ts";
import { Media } from "./collections/Media.ts";
import { Posts } from "./collections/Posts.ts";
import { Careers, Faqs, Pages } from "./collections/site.ts";
import { Users } from "./collections/Users.ts";
import { migrations } from "./migrations/index.ts";
import { publicEndpoints } from "./public.ts";
import { bootstrap } from "./seed.ts";

export default buildConfig({
  admin: { user: Users.slug },
  collections: [Pages, Faqs, Careers, Events, Posts, Media, Users],
  editor: lexicalEditor(),
  secret: process.env.PAYLOAD_SECRET || "",
  // Database dibuat sendiri kalau belum ada. Skema hanya berubah lewat migrasi di src/migrations.
  db: postgresAdapter({ pool: { connectionString: process.env.DATABASE_URL, max: 5 }, push: false, prodMigrations: migrations }),
  sharp,
  graphQL: { disable: true },
  upload: { limits: { fileSize: 5_000_000 } },
  endpoints: publicEndpoints,
  onInit: bootstrap,
});
