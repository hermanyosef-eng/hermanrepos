// Menjalankan test proyek: node scripts/test.mjs unit | integration
// Bagian yang tidak saling bergantung berjalan bersamaan; output tiap bagian dicetak setelah selesai.
import { spawn } from "node:child_process";
import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const services = ["auth-service", "space-service", "booking-service", "inbox-service", "api-gateway", "payment-mock-service"];

function run(name, dir, command) {
  return new Promise((resolve) => {
    const started = Date.now();
    let output = "";
    // Semua perintah ditulis di file ini, jadi aman lewat shell (dibutuhkan npm di Windows).
    const child = spawn(command, { cwd: root + dir, shell: true });
    child.stdout.on("data", (d) => (output += d));
    child.stderr.on("data", (d) => (output += d));
    child.on("error", (err) => (output += err.message));
    child.on("close", (code) => {
      const seconds = ((Date.now() - started) / 1000).toFixed(1);
      console.log(`\n${code === 0 ? "LULUS" : "GAGAL"}  ${name} (${seconds} detik)\n${output.trimEnd()}`);
      resolve(code === 0);
    });
  });
}

const suites = {
  unit: () => [
    ...services.map((s) => run(s, `services/${s}`, "go test ./...")),
    run("frontend", "frontend", existsSync(`${root}frontend/node_modules/vitest`) ? "npm test" : "npm ci && npm test"),
  ],
  integration: () => [run("integration", "tests/integration", "go test -tags=integration -count=1 -v ./...")],
};

const suite = suites[process.argv[2]];
if (!suite) {
  console.error("Pemakaian: node scripts/test.mjs unit|integration");
  process.exit(2);
}
const results = await Promise.all(suite());
process.exit(results.every(Boolean) ? 0 : 1);
