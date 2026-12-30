import { withPayload } from "@payloadcms/next/withPayload";
import type { NextConfig } from "next";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.dirname(fileURLToPath(import.meta.url));

const config: NextConfig = { output: "standalone", turbopack: { root }, outputFileTracingRoot: root };

export default withPayload(config, { devBundleServerPackages: false });
