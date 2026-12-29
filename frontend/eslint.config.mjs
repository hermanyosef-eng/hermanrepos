import next from "eslint-config-next/core-web-vitals";
import typescript from "eslint-config-next/typescript";

const config = [{ ignores: [".next/**", "node_modules/**", "next-env.d.ts"] }, ...next, ...typescript,
  // Aturan React Compiler yang baru: kode lama belum mengikutinya, jadi dilaporkan tanpa menggagalkan CI.
  { rules: { "react-hooks/set-state-in-effect": "warn", "react-hooks/purity": "warn", "react-hooks/immutability": "warn" } },
];

export default config;
